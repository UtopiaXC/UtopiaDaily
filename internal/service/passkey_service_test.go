package service

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func TestForce2FAWithPasskeysAndTOTP(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.Permission{}, &model.Role{}, &model.RolePermission{}, &model.User{}, &model.UserPasskey{}, &model.SystemConfig{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)
	passkeyRepo := repository.NewPasskeyRepository(db)

	role := &model.Role{Name: "member"}
	if err := db.Create(role).Error; err != nil {
		t.Fatalf("create role failed: %v", err)
	}
	user := &model.User{
		Username: "alice",
		RoleID:   role.ID,
		Status:   model.UserStatusActive,
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user failed: %v", err)
	}
	if err := cfgRepo.Set("security_force_2fa", "true"); err != nil {
		t.Fatalf("set force 2fa failed: %v", err)
	}

	svc := NewAuthService(userRepo, roleRepo, cfgRepo, nil, nil, nil, nil, nil)
	svc.AttachPasskeyRepository(passkeyRepo)

	dto := svc.EnrichUserDTO(user)
	if !dto.Force2FASetup {
		t.Fatal("expected Force2FASetup=true when neither TOTP nor Passkey is set")
	}

	pk := &model.UserPasskey{
		UserID:         user.ID,
		Name:           "My Laptop",
		CredentialID:   "cred-1",
		CredentialJSON: `{"id":"Y3JlZC0x"}`,
	}
	if err := passkeyRepo.Create(pk); err != nil {
		t.Fatalf("create passkey failed: %v", err)
	}

	dto = svc.EnrichUserDTO(user)
	if dto.Force2FASetup {
		t.Fatal("expected Force2FASetup=false once user registers a Passkey")
	}
	if dto.PasskeyCount != 1 {
		t.Fatalf("expected PasskeyCount=1, got %d", dto.PasskeyCount)
	}

	// Deleting last Passkey while TOTP is disabled must be blocked when force 2FA is active
	if _, err := svc.DeletePasskey(user, pk.ID); err == nil {
		t.Fatal("expected DeletePasskey to be blocked for last factor under force 2FA")
	}
}

func TestLoginOffersPasskeyAndTOTP2FAMethods(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open sqlite failed: %v", err)
	}
	if err := db.AutoMigrate(&model.Permission{}, &model.Role{}, &model.RolePermission{}, &model.User{}, &model.UserPasskey{}, &model.UserSession{}, &model.SystemConfig{}); err != nil {
		t.Fatalf("automigrate failed: %v", err)
	}

	userRepo := repository.NewUserRepository(db)
	roleRepo := repository.NewRoleRepository(db)
	cfgRepo := repository.NewConfigRepository(db)
	passkeyRepo := repository.NewPasskeyRepository(db)
	sessionRepo := repository.NewSessionRepository(db)

	role := &model.Role{Name: "member"}
	_ = db.Create(role).Error
	pwHash, _ := security.HashPassword("StrongPass123!")
	user := &model.User{
		Username:     "bob",
		PasswordHash: pwHash,
		RoleID:       role.ID,
		Status:       model.UserStatusActive,
		TOTPEnabled:  true,
		TOTPSecret:   "JBSWY3DPEHPK3PXP",
	}
	if err := db.Create(user).Error; err != nil {
		t.Fatalf("create user: %v", err)
	}
	if err := passkeyRepo.Create(&model.UserPasskey{
		UserID:         user.ID,
		Name:           "Security Key",
		CredentialID:   "dGVzdC1jcmVkLWlk",
		CredentialJSON: `{"id":"dGVzdC1jcmVkLWlk","rawId":"dGVzdC1jcmVkLWlk","type":"public-key","publicKey":"dGVzdC1wdWJsaWMta2V5"}`,
	}); err != nil {
		t.Fatalf("create passkey: %v", err)
	}
	_ = cfgRepo.Set("base_url", "http://localhost:5197")

	jwtMgr := security.NewJWTManager("test-secret-key-32-chars-minimum!!", sessionRepo)
	captcha := security.NewAltchaProvider("test-pow-secret")
	attempts := security.NewLoginAttemptsTracker()
	svc := NewAuthService(userRepo, roleRepo, cfgRepo, jwtMgr, captcha, attempts, nil, &config.Config{})
	svc.AttachPasskeyRepository(passkeyRepo)

	ch, err := captcha.Generate(1)
	if err != nil {
		t.Fatalf("generate pow: %v", err)
	}
	powBytes, _ := json.Marshal(security.AltchaPayload{
		Algorithm: ch.Algorithm,
		Challenge: ch.Challenge,
		Number:    0,
		Salt:      ch.Salt,
		Signature: ch.Signature,
	})

	resp, err := svc.Login("bob", "StrongPass123!", string(powBytes), true, "127.0.0.1", "test-agent")
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	if !resp.Requires2FA || resp.TempToken == "" {
		t.Fatalf("expected 2FA challenge, got %+v", resp)
	}
	if !slices.Contains(resp.TwoFactorMethods, "totp") || !slices.Contains(resp.TwoFactorMethods, "passkey") {
		t.Fatalf("expected both totp and passkey in two_factor_methods, got %v", resp.TwoFactorMethods)
	}

	sessID, opts, err := svc.BeginPasskey2FA(resp.TempToken, "http://localhost:5197", "localhost:5197")
	if err != nil {
		t.Fatalf("BeginPasskey2FA failed: %v", err)
	}
	if sessID == "" || opts == nil {
		t.Fatalf("expected session_id and WebAuthn options, got sessID=%q opts=%v", sessID, opts)
	}
}
