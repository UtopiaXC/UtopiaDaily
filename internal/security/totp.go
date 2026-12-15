package security

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"fmt"
	"net/url"
	"strings"
	"time"
)

const (
	totpPeriodSeconds = 30
	totpDigits        = 6
)

// GenerateTOTPSecret creates a random 160-bit Base32-encoded secret without padding.
func GenerateTOTPSecret() (string, error) {
	buf := make([]byte, 20)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buf), nil
}

// BuildOTPAuthURI builds a standard otpauth URI compatible with authenticator apps.
func BuildOTPAuthURI(issuer, account, secret string) string {
	cleanIssuer := strings.TrimSpace(issuer)
	if cleanIssuer == "" {
		cleanIssuer = "UtopiaDaily"
	}
	cleanAccount := strings.TrimSpace(account)
	label := url.PathEscape(cleanIssuer) + ":" + url.PathEscape(cleanAccount)
	q := url.Values{}
	q.Set("secret", strings.ToUpper(strings.TrimSpace(secret)))
	q.Set("issuer", cleanIssuer)
	q.Set("algorithm", "SHA1")
	q.Set("digits", "6")
	q.Set("period", "30")
	return "otpauth://totp/" + label + "?" + q.Encode()
}

// GenerateTOTPCode computes the 6-digit RFC 6238 TOTP code for secret at time t.
func GenerateTOTPCode(secret string, t time.Time) (string, error) {
	norm := strings.ToUpper(strings.TrimSpace(secret))
	norm = strings.ReplaceAll(norm, " ", "")
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(norm)
	if err != nil {
		// Fall back cleanly if the secret carries '=' padding.
		key, err = base32.StdEncoding.DecodeString(norm)
		if err != nil {
			return "", err
		}
	}
	counter := uint64(t.Unix() / totpPeriodSeconds)
	var msg [8]byte
	binary.BigEndian.PutUint64(msg[:], counter)

	mac := hmac.New(sha1.New, key)
	_, _ = mac.Write(msg[:])
	sum := mac.Sum(nil)

	offset := sum[len(sum)-1] & 0x0f
	binCode := (uint32(sum[offset])&0x7f)<<24 |
		(uint32(sum[offset+1])&0xff)<<16 |
		(uint32(sum[offset+2])&0xff)<<8 |
		(uint32(sum[offset+3]) & 0xff)

	otp := binCode % 1000000
	return fmt.Sprintf("%06d", otp), nil
}

// VerifyTOTPCode checks code against secret using a +/- 1 time-step window.
func VerifyTOTPCode(secret, code string, now time.Time) bool {
	trimmed := strings.TrimSpace(code)
	if len(trimmed) != totpDigits {
		return false
	}
	for _, c := range trimmed {
		if c < '0' || c > '9' {
			return false
		}
	}
	for step := -1; step <= 1; step++ {
		candidateTime := now.Add(time.Duration(step*totpPeriodSeconds) * time.Second)
		expected, err := GenerateTOTPCode(secret, candidateTime)
		if err != nil {
			return false
		}
		if subtle.ConstantTimeCompare([]byte(trimmed), []byte(expected)) == 1 {
			return true
		}
	}
	return false
}
