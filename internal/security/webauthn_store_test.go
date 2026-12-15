package security

import (
	"slices"
	"testing"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

func TestWebAuthnSessionStoreOneTimeAndExpiry(t *testing.T) {
	store := NewWebAuthnSessionStore()
	data := &webauthn.SessionData{Challenge: "abc123"}

	tok, err := store.Save(42, true, data, time.Minute)
	if err != nil || tok == "" {
		t.Fatalf("Save failed: tok=%q err=%v", tok, err)
	}

	sess, ok := store.Consume(tok)
	if !ok || sess.UserID != 42 || !sess.RememberMe || sess.Data.Challenge != "abc123" {
		t.Fatalf("unexpected consumed session: ok=%v sess=%+v", ok, sess)
	}
	if _, ok := store.Consume(tok); ok {
		t.Fatal("expected second Consume on same token to fail")
	}

	expiredTok, err := store.Save(7, false, data, time.Millisecond)
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}
	time.Sleep(10 * time.Millisecond)
	if _, ok := store.Consume(expiredTok); ok {
		t.Fatal("expected expired token to fail Consume")
	}
}

func TestResolveWebAuthnConfig(t *testing.T) {
	cfg, err := ResolveWebAuthnConfig("Utopia Daily", "https://daily.example.com", "https://daily.example.com", "daily.example.com:443")
	if err != nil {
		t.Fatalf("ResolveWebAuthnConfig failed: %v", err)
	}
	if cfg.RPID != "daily.example.com" {
		t.Fatalf("expected RPID daily.example.com, got %s", cfg.RPID)
	}
	if !slices.Contains(cfg.RPOrigins, "https://daily.example.com") {
		t.Fatalf("expected origin in RPOrigins, got %v", cfg.RPOrigins)
	}

	localCfg, err := ResolveWebAuthnConfig("Utopia Daily", "http://localhost:8000", "http://localhost:5173", "localhost:8000")
	if err != nil {
		t.Fatalf("ResolveWebAuthnConfig local failed: %v", err)
	}
	if localCfg.RPID != "localhost" {
		t.Fatalf("expected localhost RPID, got %s", localCfg.RPID)
	}
	if !slices.Contains(localCfg.RPOrigins, "http://localhost:5173") {
		t.Fatalf("expected localhost dev origin to be allowed, got %v", localCfg.RPOrigins)
	}
}
