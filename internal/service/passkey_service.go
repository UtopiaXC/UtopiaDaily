package service

import (
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/model"
	"github.com/UtopiaXC/UtopiaDaily/internal/security"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type PasskeyDTO struct {
	ID         uint       `json:"id"`
	Name       string     `json:"name"`
	CreatedAt  time.Time  `json:"created_at"`
	LastUsedAt *time.Time `json:"last_used_at,omitempty"`
}

type waUserAdapter struct {
	user  *model.User
	creds []webauthn.Credential
}

func (a waUserAdapter) WebAuthnID() []byte {
	var b [8]byte
	binary.BigEndian.PutUint64(b[:], uint64(a.user.ID))
	return b[:]
}

func (a waUserAdapter) WebAuthnName() string {
	return a.user.Username
}

func (a waUserAdapter) WebAuthnDisplayName() string {
	if strings.TrimSpace(a.user.Nickname) != "" {
		return a.user.Nickname
	}
	return a.user.Username
}

func (a waUserAdapter) WebAuthnCredentials() []webauthn.Credential {
	return a.creds
}

func decodeStoredCredentials(rows []model.UserPasskey) ([]webauthn.Credential, map[string]model.UserPasskey) {
	creds := make([]webauthn.Credential, 0, len(rows))
	byCredID := make(map[string]model.UserPasskey, len(rows))
	for _, r := range rows {
		var c webauthn.Credential
		if err := json.Unmarshal([]byte(r.CredentialJSON), &c); err == nil {
			creds = append(creds, c)
			byCredID[r.CredentialID] = r
		}
	}
	return creds, byCredID
}

func (s *AuthService) buildWebAuthn(reqOrigin, reqHost string) (*webauthn.WebAuthn, error) {
	serverName := s.getStringConfig("server_name", "Utopia Daily")
	baseURL := s.getStringConfig("base_url", "")
	if baseURL == "" && s.baseCfg != nil {
		baseURL = s.baseCfg.Site.BaseURL
	}
	waCfg, err := security.ResolveWebAuthnConfig(serverName, baseURL, reqOrigin, reqHost)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrPasskeyRPConfigInvalid, map[string]any{"detail": err.Error()})
	}
	wa, err := webauthn.New(waCfg)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrPasskeyRPConfigInvalid, map[string]any{"detail": err.Error()})
	}
	return wa, nil
}

func (s *AuthService) ListPasskeys(user *model.User) ([]PasskeyDTO, error) {
	if s.passkeyRepo == nil {
		return []PasskeyDTO{}, nil
	}
	rows, err := s.passkeyRepo.ListByUserID(user.ID)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	out := make([]PasskeyDTO, 0, len(rows))
	for _, r := range rows {
		out = append(out, PasskeyDTO{
			ID:         r.ID,
			Name:       r.Name,
			CreatedAt:  r.CreatedAt,
			LastUsedAt: r.LastUsedAt,
		})
	}
	return out, nil
}

func (s *AuthService) BeginPasskeyRegistration(user *model.User, reqOrigin, reqHost string) (string, *protocol.CredentialCreation, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return "", nil, err
	}
	rows, err := s.passkeyRepo.ListByUserID(user.ID)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	creds, _ := decodeStoredCredentials(rows)
	exclude := make([]protocol.CredentialDescriptor, 0, len(creds))
	for _, c := range creds {
		exclude = append(exclude, protocol.CredentialDescriptor{
			Type:         protocol.PublicKeyCredentialType,
			CredentialID: c.ID,
		})
	}

	adapter := waUserAdapter{user: user, creds: creds}
	options, sessData, err := wa.BeginRegistration(
		adapter,
		webauthn.WithAuthenticatorSelection(protocol.AuthenticatorSelection{
			ResidentKey:      protocol.ResidentKeyRequirementPreferred,
			UserVerification: protocol.VerificationPreferred,
		}),
		webauthn.WithExclusions(exclude),
	)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	sessionID, err := s.webauthnStore.Save(user.ID, false, sessData, 5*time.Minute)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	return sessionID, options, nil
}

func (s *AuthService) FinishPasskeyRegistration(user *model.User, sessionID, name, reqOrigin, reqHost string, rawBody []byte) (*PasskeyDTO, UserDTO, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil {
		return nil, UserDTO{}, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	sess, ok := s.webauthnStore.Consume(sessionID)
	if !ok || sess.UserID != user.ID {
		return nil, UserDTO{}, common.NewAPIError(http.StatusBadRequest, common.ErrPasskeySessionInvalid)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return nil, UserDTO{}, err
	}
	parsed, err := protocol.ParseCredentialCreationResponseBytes(rawBody)
	if err != nil {
		return nil, UserDTO{}, common.NewAPIError(http.StatusBadRequest, common.ErrPasskeyVerifyFailed, map[string]any{"detail": err.Error()})
	}

	rows, _ := s.passkeyRepo.ListByUserID(user.ID)
	creds, _ := decodeStoredCredentials(rows)
	adapter := waUserAdapter{user: user, creds: creds}

	cred, err := wa.CreateCredential(adapter, *sess.Data, parsed)
	if err != nil {
		return nil, UserDTO{}, common.NewAPIError(http.StatusBadRequest, common.ErrPasskeyVerifyFailed, map[string]any{"detail": err.Error()})
	}
	credJSON, err := json.Marshal(cred)
	if err != nil {
		return nil, UserDTO{}, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}

	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		cleanName = "Passkey " + time.Now().Format("2006-01-02 15:04")
	}
	if len(cleanName) > 120 {
		cleanName = cleanName[:120]
	}

	credID := base64.RawURLEncoding.EncodeToString(cred.ID)
	rec := &model.UserPasskey{
		UserID:         user.ID,
		Name:           cleanName,
		CredentialID:   credID,
		CredentialJSON: string(credJSON),
		SignCount:      cred.Authenticator.SignCount,
	}
	if err := s.passkeyRepo.Create(rec); err != nil {
		return nil, UserDTO{}, common.SanitizeDBError(err)
	}

	if s.bus != nil {
		s.bus.Emit(model.EventLevelNormal, model.EventCategorySecurity, "event.auth.passkey_added", map[string]any{
			"username": user.Username,
			"name":     cleanName,
		}, nil, "user", user.Username)
	}

	fresh, err := s.userRepo.FindByID(user.ID)
	if err != nil {
		fresh = user
	}
	return &PasskeyDTO{
		ID:         rec.ID,
		Name:       rec.Name,
		CreatedAt:  rec.CreatedAt,
		LastUsedAt: rec.LastUsedAt,
	}, s.EnrichUserDTO(fresh), nil
}

func (s *AuthService) RenamePasskey(user *model.User, id uint, name string) error {
	if s.passkeyRepo == nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrPasskeyNotFound)
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" {
		return common.NewAPIError(http.StatusBadRequest, common.ErrValidationFailed)
	}
	if _, err := s.passkeyRepo.FindByIDAndUser(id, user.ID); err != nil {
		return common.NewAPIError(http.StatusNotFound, common.ErrPasskeyNotFound)
	}
	if err := s.passkeyRepo.Rename(id, user.ID, cleanName); err != nil {
		return common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	return nil
}

func (s *AuthService) DeletePasskey(user *model.User, id uint) (UserDTO, error) {
	if s.passkeyRepo == nil {
		return UserDTO{}, common.NewAPIError(http.StatusNotFound, common.ErrPasskeyNotFound)
	}
	rec, err := s.passkeyRepo.FindByIDAndUser(id, user.ID)
	if err != nil {
		return UserDTO{}, common.NewAPIError(http.StatusNotFound, common.ErrPasskeyNotFound)
	}

	fresh, err := s.userRepo.FindByID(user.ID)
	if err != nil {
		return UserDTO{}, common.NewAPIError(http.StatusNotFound, common.ErrAuthUserNotFound)
	}
	if s.isForce2FAEnabled() && !fresh.TOTPEnabled {
		cnt, _ := s.passkeyRepo.CountByUserID(fresh.ID)
		if cnt <= 1 {
			return UserDTO{}, common.NewAPIError(http.StatusForbidden, common.Err2FAForceEnabled)
		}
	}

	rowsDeleted, err := s.passkeyRepo.Delete(id, user.ID)
	if err != nil {
		return UserDTO{}, common.NewAPIError(http.StatusInternalServerError, common.ErrDatabaseError)
	}
	if rowsDeleted == 0 {
		return UserDTO{}, common.NewAPIError(http.StatusNotFound, common.ErrPasskeyNotFound)
	}

	if s.bus != nil {
		s.bus.Emit(model.EventLevelWarning, model.EventCategorySecurity, "event.auth.passkey_removed", map[string]any{
			"username": fresh.Username,
			"name":     rec.Name,
		}, nil, "user", fresh.Username)
	}
	return s.EnrichUserDTO(fresh), nil
}

func (s *AuthService) BeginPasskeyLogin(account string, rememberMe bool, reqOrigin, reqHost string) (string, *protocol.CredentialAssertion, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return "", nil, err
	}

	account = strings.TrimSpace(account)
	var targetUserID uint
	var options *protocol.CredentialAssertion
	var sessData *webauthn.SessionData

	if account != "" {
		user, uErr := s.userRepo.FindByAccount(account)
		if uErr != nil {
			return "", nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyNotFound)
		}
		return s.beginPasskeyAssertionForUser(user, rememberMe, wa)
	}
	options, sessData, err = wa.BeginDiscoverableLogin()
	targetUserID = 0
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	sessionID, err := s.webauthnStore.Save(targetUserID, rememberMe, sessData, 5*time.Minute)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	return sessionID, options, nil
}

func (s *AuthService) beginPasskeyAssertionForUser(user *model.User, rememberMe bool, wa *webauthn.WebAuthn) (string, *protocol.CredentialAssertion, error) {
	rows, lErr := s.passkeyRepo.ListByUserID(user.ID)
	if lErr != nil || len(rows) == 0 {
		return "", nil, common.NewAPIError(http.StatusBadRequest, common.ErrPasskeyNotFound)
	}
	creds, _ := decodeStoredCredentials(rows)
	adapter := waUserAdapter{user: user, creds: creds}
	options, sessData, err := wa.BeginLogin(adapter)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	sessionID, err := s.webauthnStore.Save(user.ID, rememberMe, sessData, 5*time.Minute)
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	return sessionID, options, nil
}

// BeginPasskey2FA starts a WebAuthn assertion challenge bound to a password-authenticated 2FA pending token.
func (s *AuthService) BeginPasskey2FA(tempToken, reqOrigin, reqHost string) (string, *protocol.CredentialAssertion, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil || s.jwtMgr == nil {
		return "", nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	userID, tokenVer, rememberMe, err := s.jwtMgr.Verify2FAPendingToken(strings.TrimSpace(tempToken))
	if err != nil {
		return "", nil, common.NewAPIError(http.StatusUnauthorized, common.Err2FATempTokenInvalid)
	}
	user, err := s.userRepo.FindByID(userID)
	if err != nil || user.Status != model.UserStatusActive || user.TokenVersion != tokenVer {
		return "", nil, common.NewAPIError(http.StatusUnauthorized, common.Err2FATempTokenInvalid)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return "", nil, err
	}
	return s.beginPasskeyAssertionForUser(user, rememberMe, wa)
}

// FinishPasskey2FA completes login by validating both the pending 2FA token and the Passkey assertion.
func (s *AuthService) FinishPasskey2FA(tempToken, sessionID, reqOrigin, reqHost string, rawBody []byte, ip, ua string) (*AuthResponse, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil || s.jwtMgr == nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	userID, tokenVer, rememberMe, err := s.jwtMgr.Verify2FAPendingToken(strings.TrimSpace(tempToken))
	if err != nil {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.Err2FATempTokenInvalid)
	}
	sess, ok := s.webauthnStore.Consume(sessionID)
	if !ok || sess.UserID == 0 || sess.UserID != userID {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeySessionInvalid)
	}
	user, uErr := s.userRepo.FindByID(userID)
	if uErr != nil || user.Status != model.UserStatusActive || user.TokenVersion != tokenVer {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.Err2FATempTokenInvalid)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(rawBody)
	if err != nil {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed, map[string]any{"detail": err.Error()})
	}
	rows, _ := s.passkeyRepo.ListByUserID(user.ID)
	creds, _ := decodeStoredCredentials(rows)
	adapter := waUserAdapter{user: user, creds: creds}
	cred, vErr := wa.ValidateLogin(adapter, *sess.Data, parsed)
	if vErr != nil {
		if s.bus != nil {
			s.bus.Emit(model.EventLevelWarning, model.EventCategorySecurity, "event.auth.2fa_failed", map[string]any{
				"username": user.Username,
				"method":   "passkey",
			}, map[string]any{"ip": ip}, "user", user.Username)
		}
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed, map[string]any{"detail": vErr.Error()})
	}
	return s.completePasskeySession(user, cred, rememberMe, ip, ua, true)
}

func (s *AuthService) FinishPasskeyLogin(sessionID, reqOrigin, reqHost string, rawBody []byte, ip, ua string) (*AuthResponse, error) {
	if s.passkeyRepo == nil || s.webauthnStore == nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}
	sess, ok := s.webauthnStore.Consume(sessionID)
	if !ok {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeySessionInvalid)
	}
	wa, err := s.buildWebAuthn(reqOrigin, reqHost)
	if err != nil {
		return nil, err
	}
	parsed, err := protocol.ParseCredentialRequestResponseBytes(rawBody)
	if err != nil {
		return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed, map[string]any{"detail": err.Error()})
	}

	var matchedUser *model.User
	var validatedCred *webauthn.Credential

	if sess.UserID > 0 {
		u, uErr := s.userRepo.FindByID(sess.UserID)
		if uErr != nil {
			return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed)
		}
		rows, _ := s.passkeyRepo.ListByUserID(u.ID)
		creds, _ := decodeStoredCredentials(rows)
		adapter := waUserAdapter{user: u, creds: creds}
		cred, vErr := wa.ValidateLogin(adapter, *sess.Data, parsed)
		if vErr != nil {
			return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed, map[string]any{"detail": vErr.Error()})
		}
		matchedUser = u
		validatedCred = cred
	} else {
		_, cred, vErr := wa.ValidatePasskeyLogin(func(rawID, userHandle []byte) (webauthn.User, error) {
			credID := base64.RawURLEncoding.EncodeToString(rawID)
			pk, pErr := s.passkeyRepo.FindByCredentialID(credID)
			if pErr != nil {
				return nil, errors.New("passkey credential not registered")
			}
			u, uErr := s.userRepo.FindByID(pk.UserID)
			if uErr != nil {
				return nil, errors.New("passkey owner not found")
			}
			rows, _ := s.passkeyRepo.ListByUserID(u.ID)
			creds, _ := decodeStoredCredentials(rows)
			matchedUser = u
			return waUserAdapter{user: u, creds: creds}, nil
		}, *sess.Data, parsed)
		if vErr != nil || matchedUser == nil {
			detail := ""
			if vErr != nil {
				detail = vErr.Error()
			}
			return nil, common.NewAPIError(http.StatusUnauthorized, common.ErrPasskeyVerifyFailed, map[string]any{"detail": detail})
		}
		validatedCred = cred
	}

	return s.completePasskeySession(matchedUser, validatedCred, sess.RememberMe, ip, ua, false)
}

func (s *AuthService) completePasskeySession(matchedUser *model.User, validatedCred *webauthn.Credential, rememberMe bool, ip, ua string, as2FA bool) (*AuthResponse, error) {
	if matchedUser.Status != model.UserStatusActive {
		return nil, common.NewAPIError(http.StatusForbidden, common.ErrAuthUserBanned)
	}

	if validatedCred != nil {
		credID := base64.RawURLEncoding.EncodeToString(validatedCred.ID)
		if pkRow, err := s.passkeyRepo.FindByCredentialID(credID); err == nil {
			if credBytes, mErr := json.Marshal(validatedCred); mErr == nil {
				_ = s.passkeyRepo.UpdateCredentialUsage(pkRow.ID, string(credBytes), validatedCred.Authenticator.SignCount, time.Now().UTC())
			}
		}
	}

	if matchedUser.FailedLoginAttempts > 0 || matchedUser.LockoutUntil != nil {
		_ = s.userRepo.UpdateFields(matchedUser.ID, map[string]any{
			"failed_login_attempts": 0,
			"lockout_until":         nil,
		})
	}

	accessTTL, refreshTTL := s.getTokenTTLs()
	if !rememberMe {
		refreshTTL = 24 * time.Hour
	}
	pair, err := s.jwtMgr.IssueTokens(matchedUser, ip, ua, rememberMe, accessTTL, refreshTTL)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrInternalServerError)
	}

	if s.bus != nil {
		meta := map[string]any{"ip": ip, "passkey": true}
		if as2FA {
			meta["2fa"] = "passkey"
		}
		s.bus.Emit(model.EventLevelNormal, model.EventCategoryUser, "event.auth.login_success", map[string]any{
			"username": matchedUser.Username,
		}, meta, "user", matchedUser.Username)
	}

	return &AuthResponse{
		AccessToken:  pair.AccessToken,
		RefreshToken: pair.RefreshToken,
		ExpiresIn:    pair.ExpiresIn,
		User:         s.EnrichUserDTO(matchedUser),
	}, nil
}
