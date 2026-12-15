package security

import (
	"errors"
	"net"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
)

// WebAuthnSession holds an active registration or login challenge between begin and finish calls.
type WebAuthnSession struct {
	UserID     uint
	RememberMe bool
	Data       *webauthn.SessionData
	ExpiresAt  time.Time
}

// WebAuthnSessionStore stores short-lived WebAuthn ceremony challenges in memory with one-time consumption.
type WebAuthnSessionStore struct {
	mu       sync.Mutex
	sessions map[string]WebAuthnSession
}

func NewWebAuthnSessionStore() *WebAuthnSessionStore {
	return &WebAuthnSessionStore{
		sessions: make(map[string]WebAuthnSession),
	}
}

func (s *WebAuthnSessionStore) Save(userID uint, rememberMe bool, data *webauthn.SessionData, ttl time.Duration) (string, error) {
	if data == nil {
		return "", errors.New("session data cannot be nil")
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	token, err := GenerateRandomToken(24)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.sessions == nil {
		s.sessions = make(map[string]WebAuthnSession)
	}
	for k, v := range s.sessions {
		if now.After(v.ExpiresAt) {
			delete(s.sessions, k)
		}
	}
	s.sessions[token] = WebAuthnSession{
		UserID:     userID,
		RememberMe: rememberMe,
		Data:       data,
		ExpiresAt:  now.Add(ttl),
	}
	return token, nil
}

func (s *WebAuthnSessionStore) Consume(token string) (*WebAuthnSession, bool) {
	trimmed := strings.TrimSpace(token)
	if trimmed == "" {
		return nil, false
	}
	now := time.Now().UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	sess, ok := s.sessions[trimmed]
	if !ok {
		return nil, false
	}
	delete(s.sessions, trimmed)
	if now.After(sess.ExpiresAt) {
		return nil, false
	}
	return &sess, true
}

func extractHostname(hostport string) string {
	trimmed := strings.TrimSpace(hostport)
	if trimmed == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(trimmed); err == nil {
		return strings.ToLower(strings.Trim(h, "[]"))
	}
	return strings.ToLower(strings.Trim(trimmed, "[]"))
}

// ResolveWebAuthnConfig computes RPID and allowed RPOrigins for WebAuthn from request headers and system config.
func ResolveWebAuthnConfig(serverName, baseURLConfig, reqOrigin, reqHost string) (*webauthn.Config, error) {
	displayName := strings.TrimSpace(serverName)
	if displayName == "" {
		displayName = "Utopia Daily"
	}

	originsSet := make(map[string]bool)
	var origins []string
	addOrigin := func(raw string) {
		trimmed := strings.TrimRight(strings.TrimSpace(raw), "/")
		if trimmed == "" {
			return
		}
		u, err := url.Parse(trimmed)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return
		}
		norm := strings.ToLower(u.Scheme) + "://" + strings.ToLower(u.Host)
		if !originsSet[norm] {
			originsSet[norm] = true
			origins = append(origins, norm)
		}
	}

	for _, part := range strings.FieldsFunc(baseURLConfig, func(r rune) bool {
		return r == ',' || r == '\n' || r == '\r'
	}) {
		addOrigin(part)
	}

	reqOrigClean := strings.TrimRight(strings.TrimSpace(reqOrigin), "/")
	if reqOrigClean != "" {
		if u, err := url.Parse(reqOrigClean); err == nil && u.Scheme != "" && u.Host != "" {
			reqHostName := extractHostname(reqHost)
			origHostName := extractHostname(u.Host)
			// Allow request Origin when its host matches the request Host or is localhost loopback.
			if origHostName != "" && (origHostName == reqHostName || origHostName == "localhost" || origHostName == "127.0.0.1") {
				addOrigin(reqOrigClean)
			}
		}
	}

	rpID := extractHostname(reqHost)
	if rpID == "" && len(origins) > 0 {
		if u, err := url.Parse(origins[0]); err == nil {
			rpID = extractHostname(u.Host)
		}
	}
	if rpID == "" {
		rpID = "localhost"
	}
	if len(origins) == 0 {
		if reqHost != "" {
			addOrigin("https://" + reqHost)
			addOrigin("http://" + reqHost)
		} else {
			addOrigin("http://localhost:5197")
		}
	}

	return &webauthn.Config{
		RPDisplayName: displayName,
		RPID:          rpID,
		RPOrigins:     origins,
	}, nil
}
