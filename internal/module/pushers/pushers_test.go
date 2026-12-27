package pushers

import (
	"context"
	"strings"
	"testing"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/mailer"
)

type stubConfig struct {
	vals map[string]any
}

func (s stubConfig) GetString(key string) string {
	v, ok := s.vals[key]
	if !ok || v == nil {
		return ""
	}
	if str, ok := v.(string); ok {
		return str
	}
	return ""
}

func (s stubConfig) GetInt(key string, fallback int) int {
	v, ok := s.vals[key]
	if !ok {
		return fallback
	}
	if i, ok := v.(int); ok {
		return i
	}
	return fallback
}

func (s stubConfig) GetBool(key string) bool {
	v, ok := s.vals[key]
	if !ok {
		return false
	}
	b, _ := v.(bool)
	return b
}

func (s stubConfig) GetStringSlice(string) []string                    { return nil }
func (s stubConfig) GetOptionConfigs(string) map[string]map[string]any { return nil }
func (s stubConfig) RawMap() map[string]any                            { return s.vals }
func (s stubConfig) GetSystemConfig(string) string                     { return "" }

func TestSMTPPushModuleMetadataAndValidation(t *testing.T) {
	mod := NewSMTPPushModule()
	meta := mod.Meta()
	if meta.ID != "smtp_pusher" || meta.Version != "0.0.2" {
		t.Fatalf("unexpected smtp_pusher metadata: %+v", meta)
	}
	if len(mod.UserConfigSchema()) == 0 {
		t.Fatalf("expected smtp_pusher to declare user config schema")
	}
	if err := mod.Push(context.Background(), "", stubConfig{vals: map[string]any{}}, module.PushPayload{
		Title:    "Daily Brief",
		Articles: []mailer.DigestArticle{{Title: "Item 1"}},
	}); err == nil || !strings.Contains(err.Error(), "recipient") {
		t.Fatalf("expected empty recipient error, got %v", err)
	}
	if res := mod.TestConfig(context.Background(), stubConfig{vals: map[string]any{}}); res.Success {
		t.Fatalf("expected test connection failure without SMTP config")
	}
}
