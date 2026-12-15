package service

import (
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/repository"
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
