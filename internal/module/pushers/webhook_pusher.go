package pushers

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type WebhookPushModule struct {
	client *http.Client
}

func NewWebhookPushModule() *WebhookPushModule {
	return &WebhookPushModule{client: NewDefaultHTTPClient()}
}

func (w *WebhookPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "webhook_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (w *WebhookPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "default_webhook_url", Type: "string", DefaultValue: "", SortOrder: 1},
		{Key: "payload_format", Type: "select", DefaultValue: "utopia_json", Options: []string{"utopia_json", "slack_compatible", "text_plain"}, SortOrder: 2},
		{Key: "auth_header_name", Type: "string", DefaultValue: "Authorization", SortOrder: 3},
		{Key: "auth_header_value", Type: "password", Secret: true, DefaultValue: "", SortOrder: 4},
	}
}

func (w *WebhookPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (w *WebhookPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.webhook_pusher.name":                            "通用 Webhook 网页钩子",
			"module.webhook_pusher.description":                     "向任意自定义 HTTP Webhook 地址推送结构化 JSON 或纯文本摘要",
			"module.webhook_pusher.config.default_webhook_url.desc": "默认 Webhook 地址",
			"module.webhook_pusher.config.default_webhook_url.hint": "接收推送消息的默认 HTTP 或 HTTPS 回调地址，个人任务接收目标留空时使用",
			"module.webhook_pusher.config.payload_format.desc":      "请求载荷格式",
			"module.webhook_pusher.config.payload_format.hint":      "选择 utopia_json 完整结构、slack_compatible 文本或纯文本",
			"module.webhook_pusher.config.auth_header_name.desc":    "鉴权请求头名称",
			"module.webhook_pusher.config.auth_header_name.hint":    "可选认证请求头名称，例如 Authorization 或 X-Webhook-Token",
			"module.webhook_pusher.config.auth_header_value.desc":   "鉴权请求头密钥",
			"module.webhook_pusher.config.auth_header_value.hint":   "可选认证请求头内容",
		},
		"en_US": {
			"module.webhook_pusher.name":                            "Generic HTTP Webhook",
			"module.webhook_pusher.description":                     "Delivers structured JSON or plain text news digests to any HTTP webhook URL",
			"module.webhook_pusher.config.default_webhook_url.desc": "Default Webhook URL",
			"module.webhook_pusher.config.default_webhook_url.hint": "Fallback webhook endpoint used when personal task recipient is empty",
			"module.webhook_pusher.config.payload_format.desc":      "Payload Format",
			"module.webhook_pusher.config.payload_format.hint":      "Select utopia_json full payload, slack_compatible text, or text_plain",
			"module.webhook_pusher.config.auth_header_name.desc":    "Auth Header Name",
			"module.webhook_pusher.config.auth_header_name.hint":    "Optional HTTP header name such as Authorization or X-Webhook-Token",
			"module.webhook_pusher.config.auth_header_value.desc":   "Auth Header Value",
			"module.webhook_pusher.config.auth_header_value.hint":   "Optional secret token value sent in the auth header",
		},
	}
}

func (w *WebhookPushModule) resolveTarget(cfg module.ConfigAccessor, recipient string) string {
	r := strings.TrimSpace(recipient)
	if strings.HasPrefix(r, "http://") || strings.HasPrefix(r, "https://") {
		return r
	}
	return strings.TrimSpace(cfg.GetString("default_webhook_url"))
}

func (w *WebhookPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	targetURL := w.resolveTarget(cfg, payload.Recipient)
	if targetURL == "" {
		return errors.New("webhook url is empty")
	}
	headers := map[string]string{}
	if k := strings.TrimSpace(cfg.GetString("auth_header_name")); k != "" {
		if v := strings.TrimSpace(cfg.GetString("auth_header_value")); v != "" {
			headers[k] = v
		}
	}
	format := strings.ToLower(strings.TrimSpace(cfg.GetString("payload_format")))
	if format == "text_plain" {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, targetURL, bytes.NewBufferString(ResolvePushText(payload)))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "text/plain; charset=utf-8")
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		resp, err := w.client.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			raw, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
			return fmt.Errorf("webhook status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
		}
		return nil
	}
	if format == "slack_compatible" {
		_, err := PostJSON(ctx, w.client, targetURL, headers, map[string]any{
			"text": ResolvePushMarkdown(payload),
		})
		return err
	}
	_, err := PostJSON(ctx, w.client, targetURL, headers, map[string]any{
		"title":    ResolvePushTitle(payload),
		"articles": payload.Articles,
		"rendered": payload.Rendered,
	})
	return err
}

func (w *WebhookPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := w.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily Webhook Test",
		Rendered: &module.RenderedPush{
			Subject:  "UtopiaDaily Webhook Test",
			Markdown: "**UtopiaDaily Webhook Test**\n\nConnectivity check succeeded.",
			Text:     "UtopiaDaily Webhook Test: Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "webhook delivered")
}
