package security

import (
	"strings"
	"testing"
	"time"
)

func TestTOTPGenerateBuildAndVerify(t *testing.T) {
	secret, err := GenerateTOTPSecret()
	if err != nil {
		t.Fatalf("GenerateTOTPSecret failed: %v", err)
	}
	if len(secret) != 32 {
		t.Fatalf("expected 32-char Base32 secret, got %d (%q)", len(secret), secret)
	}

	uri := BuildOTPAuthURI("Utopia Daily", "alice", secret)
	if !strings.HasPrefix(uri, "otpauth://totp/Utopia%20Daily:alice?") {
		t.Fatalf("unexpected otpauth URI prefix: %s", uri)
	}
	if !strings.Contains(uri, "secret="+secret) {
		t.Fatalf("expected secret in otpauth URI: %s", uri)
	}

	now := time.Unix(1700000000, 0).UTC()
	code, err := GenerateTOTPCode(secret, now)
	if err != nil {
		t.Fatalf("GenerateTOTPCode failed: %v", err)
	}
	if len(code) != 6 {
		t.Fatalf("expected 6-digit code, got %q", code)
	}

	if !VerifyTOTPCode(secret, code, now) {
		t.Fatal("expected exact-window code to verify")
	}
	if !VerifyTOTPCode(secret, code, now.Add(30*time.Second)) {
		t.Fatal("expected +1 time step skew to verify")
	}
	if !VerifyTOTPCode(secret, code, now.Add(-30*time.Second)) {
		t.Fatal("expected -1 time step skew to verify")
	}
	if VerifyTOTPCode(secret, code, now.Add(90*time.Second)) {
		t.Fatal("expected +3 time steps skew to be rejected")
	}
	if VerifyTOTPCode(secret, "abcdef", now) || VerifyTOTPCode(secret, "12345", now) {
		t.Fatal("expected malformed code to be rejected")
	}
}
