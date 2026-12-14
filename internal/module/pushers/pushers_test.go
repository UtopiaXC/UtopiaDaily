package pushers

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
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

func (s stubConfig) GetStringSlice(string) []string { return nil }
func (s stubConfig) RawMap() map[string]any         { return s.vals }
func (s stubConfig) GetSystemConfig(string) string  { return "" }

func samplePayload() module.PushPayload {
	return module.PushPayload{
		Title: "Daily Brief",
		Articles: []mailer.DigestArticle{
			{Title: "Hello World", Summary: "Test article summary", SourceName: "TestSource", ExternalURL: "https://example.com"},
		},
	}
}

func TestPushModulesDelivery(t *testing.T) {
	ctx := context.Background()

	t.Run("webhook json", func(t *testing.T) {
		var gotAuth string
		var gotBody string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotAuth = r.Header.Get("X-Token")
			b, _ := io.ReadAll(r.Body)
			gotBody = string(b)
			w.WriteHeader(http.StatusOK)
		}))
		defer srv.Close()

		p := NewWebhookPushModule()
		err := p.Push(ctx, "", stubConfig{vals: map[string]any{
			"default_webhook_url": srv.URL,
			"payload_format":      "utopia_json",
			"auth_header_name":    "X-Token",
			"auth_header_value":   "secret123",
		}}, samplePayload())
		if err != nil {
			t.Fatalf("webhook push failed: %v", err)
		}
		if gotAuth != "secret123" || !strings.Contains(gotBody, "Daily Brief") {
			t.Fatalf("unexpected webhook request: auth=%q body=%q", gotAuth, gotBody)
		}
	})

	t.Run("telegram bot", func(t *testing.T) {
		var gotPath string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			_, _ = w.Write([]byte(`{"ok":true}`))
		}))
		defer srv.Close()

		p := NewTelegramPushModule()
		err := p.Push(ctx, "", stubConfig{vals: map[string]any{
			"bot_token":       "123:ABC",
			"default_chat_id": "998877",
			"api_base_url":    srv.URL,
			"parse_mode":      "HTML",
		}}, samplePayload())
		if err != nil {
			t.Fatalf("telegram push failed: %v", err)
		}
		if gotPath != "/bot123:ABC/sendMessage" {
			t.Fatalf("unexpected telegram path: %s", gotPath)
		}
	})

	t.Run("feishu signed card", func(t *testing.T) {
		var payload map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_ = json.NewDecoder(r.Body).Decode(&payload)
			_, _ = w.Write([]byte(`{"code":0,"msg":"success"}`))
		}))
		defer srv.Close()

		p := NewFeishuPushModule()
		err := p.Push(ctx, "", stubConfig{vals: map[string]any{
			"webhook_url": srv.URL,
			"sign_secret": "fs_sec",
		}}, samplePayload())
		if err != nil {
			t.Fatalf("feishu push failed: %v", err)
		}
		if payload["msg_type"] != "interactive" || payload["sign"] == "" {
			t.Fatalf("unexpected feishu payload: %+v", payload)
		}
	})

	t.Run("dingtalk signed markdown", func(t *testing.T) {
		var gotQuery string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotQuery = r.URL.RawQuery
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		}))
		defer srv.Close()

		p := NewDingTalkPushModule()
		err := p.Push(ctx, "", stubConfig{vals: map[string]any{
			"webhook_url": srv.URL,
			"sign_secret": "SECabc",
		}}, samplePayload())
		if err != nil {
			t.Fatalf("dingtalk push failed: %v", err)
		}
		if !strings.Contains(gotQuery, "timestamp=") || !strings.Contains(gotQuery, "sign=") {
			t.Fatalf("expected signed query params, got %s", gotQuery)
		}
	})

	t.Run("wecom bot", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"errcode":0,"errmsg":"ok"}`))
		}))
		defer srv.Close()

		p := NewWeComPushModule()
		if err := p.Push(ctx, "", stubConfig{vals: map[string]any{"webhook_url": srv.URL}}, samplePayload()); err != nil {
			t.Fatalf("wecom push failed: %v", err)
		}
	})

	t.Run("qq onebot group override", func(t *testing.T) {
		var gotPath string
		var gotBody map[string]any
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotPath = r.URL.Path
			_ = json.NewDecoder(r.Body).Decode(&gotBody)
			_, _ = w.Write([]byte(`{"status":"ok","retcode":0}`))
		}))
		defer srv.Close()

		p := NewQQOneBotPushModule()
		pl := samplePayload()
		pl.Recipient = "group:654321"
		if err := p.Push(ctx, "", stubConfig{vals: map[string]any{"api_url": srv.URL, "access_token": "tok"}}, pl); err != nil {
			t.Fatalf("onebot push failed: %v", err)
		}
		if gotPath != "/send_group_msg" || gotBody["group_id"] != float64(654321) {
			t.Fatalf("unexpected onebot request: path=%s body=%+v", gotPath, gotBody)
		}
	})

	t.Run("discord webhook", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		}))
		defer srv.Close()

		p := NewDiscordPushModule()
		if err := p.Push(ctx, "", stubConfig{vals: map[string]any{"webhook_url": srv.URL}}, samplePayload()); err != nil {
			t.Fatalf("discord push failed: %v", err)
		}
	})

	t.Run("bark ios", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte(`{"code":200,"message":"success"}`))
		}))
		defer srv.Close()

		p := NewBarkPushModule()
		if err := p.Push(ctx, "", stubConfig{vals: map[string]any{"server_url": srv.URL, "device_key": "dev1"}}, samplePayload()); err != nil {
			t.Fatalf("bark push failed: %v", err)
		}
	})

	t.Run("gotify push", func(t *testing.T) {
		var gotKey string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotKey = r.Header.Get("X-Gotify-Key")
			_, _ = w.Write([]byte(`{"id":1}`))
		}))
		defer srv.Close()

		p := NewGotifyPushModule()
		if err := p.Push(ctx, "", stubConfig{vals: map[string]any{"server_url": srv.URL, "app_token": "gtok", "priority": 7}}, samplePayload()); err != nil {
			t.Fatalf("gotify push failed: %v", err)
		}
		if gotKey != "gtok" {
			t.Fatalf("expected X-Gotify-Key gtok, got %q", gotKey)
		}
	})
}
