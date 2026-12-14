package pushers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type GotifyPushModule struct {
	client *http.Client
}

func NewGotifyPushModule() *GotifyPushModule {
	return &GotifyPushModule{client: NewDefaultHTTPClient()}
}

func (g *GotifyPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "gotify_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (g *GotifyPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "server_url", Type: "string", DefaultValue: "", SortOrder: 1},
		{Key: "app_token", Type: "password", Secret: true, DefaultValue: "", SortOrder: 2},
		{Key: "priority", Type: "int", DefaultValue: "5", SortOrder: 3},
	}
}

func (g *GotifyPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (g *GotifyPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.gotify_pusher.name":                   "Gotify 自托管推送",
			"module.gotify_pusher.description":            "通过自托管 Gotify 服务 API 向桌面与移动端客户端推送 Markdown 简报",
			"module.gotify_pusher.config.server_url.desc": "Gotify 服务地址",
			"module.gotify_pusher.config.server_url.hint": "自托管 Gotify 实例的基础访问地址",
			"module.gotify_pusher.config.app_token.desc":  "应用 Token",
			"module.gotify_pusher.config.app_token.hint":  "Gotify 后台创建应用后生成的 X-Gotify-Key 令牌",
			"module.gotify_pusher.config.priority.desc":   "消息优先级",
			"module.gotify_pusher.config.priority.hint":   "填写 0 至 10 之间的通知优先级整数",
		},
		"en_US": {
			"module.gotify_pusher.name":                   "Gotify Push",
			"module.gotify_pusher.description":            "Pushes Markdown news digests through a self-hosted Gotify server",
			"module.gotify_pusher.config.server_url.desc": "Gotify Server URL",
			"module.gotify_pusher.config.server_url.hint": "Base URL of your self-hosted Gotify instance",
			"module.gotify_pusher.config.app_token.desc":  "Application Token",
			"module.gotify_pusher.config.app_token.hint":  "Gotify X-Gotify-Key application token",
			"module.gotify_pusher.config.priority.desc":   "Priority",
			"module.gotify_pusher.config.priority.hint":   "Notification priority integer between 0 and 10",
		},
	}
}

func (g *GotifyPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	serverURL := strings.TrimRight(strings.TrimSpace(cfg.GetString("server_url")), "/")
	if serverURL == "" {
		return errors.New("gotify server_url is empty")
	}
	token := strings.TrimSpace(payload.Recipient)
	if token == "" || strings.Contains(token, "@") {
		token = strings.TrimSpace(cfg.GetString("app_token"))
	}
	if token == "" {
		return errors.New("gotify app_token is empty")
	}
	priority := cfg.GetInt("priority", 5)

	endpoint := fmt.Sprintf("%s/message", serverURL)
	_, err := PostJSON(ctx, g.client, endpoint, map[string]string{"X-Gotify-Key": token}, map[string]any{
		"title":    ResolvePushTitle(payload),
		"message":  ResolvePushMarkdown(payload),
		"priority": priority,
		"extras": map[string]any{
			"client::display": map[string]any{
				"contentType": "text/markdown",
			},
		},
	})
	return err
}

func (g *GotifyPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := g.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily Gotify Test",
		Rendered: &module.RenderedPush{
			Subject:  "UtopiaDaily Gotify Test",
			Markdown: "Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "gotify notification sent")
}
