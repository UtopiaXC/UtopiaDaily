package pushers

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type DiscordPushModule struct {
	client *http.Client
}

func NewDiscordPushModule() *DiscordPushModule {
	return &DiscordPushModule{client: NewDefaultHTTPClient()}
}

func (d *DiscordPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "discord_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (d *DiscordPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "webhook_url", Type: "string", DefaultValue: "", SortOrder: 1},
		{Key: "username", Type: "string", DefaultValue: "Utopia Daily", SortOrder: 2},
	}
}

func (d *DiscordPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (d *DiscordPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.discord_pusher.name":                    "Discord Webhook",
			"module.discord_pusher.description":             "通过 Discord 频道官方 Webhook 推送新闻摘要与嵌入消息",
			"module.discord_pusher.config.webhook_url.desc": "频道 Webhook 地址",
			"module.discord_pusher.config.webhook_url.hint": "Discord 频道整合设置中生成的 Webhook 链接",
			"module.discord_pusher.config.username.desc":    "发送者显示名称",
			"module.discord_pusher.config.username.hint":    "可选覆盖频道消息显示的机器人昵称",
		},
		"en_US": {
			"module.discord_pusher.name":                    "Discord Webhook",
			"module.discord_pusher.description":             "Delivers news digests to a Discord channel via official Webhook API",
			"module.discord_pusher.config.webhook_url.desc": "Webhook URL",
			"module.discord_pusher.config.webhook_url.hint": "Channel Webhook URL created inside Discord server settings",
			"module.discord_pusher.config.username.desc":    "Bot Display Name",
			"module.discord_pusher.config.username.hint":    "Optional display username shown on posted Discord messages",
		},
	}
}

func (d *DiscordPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	targetURL := strings.TrimSpace(payload.Recipient)
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = strings.TrimSpace(cfg.GetString("webhook_url"))
	}
	if targetURL == "" {
		return errors.New("discord webhook_url is empty")
	}
	username := strings.TrimSpace(cfg.GetString("username"))
	if username == "" {
		username = "Utopia Daily"
	}

	title := ResolvePushTitle(payload)
	md := ResolvePushMarkdown(payload)
	for idx, chunk := range SplitRunes(md, 1800) {
		body := map[string]any{
			"username": username,
		}
		if idx == 0 {
			body["embeds"] = []map[string]any{
				{
					"title":       title,
					"description": chunk,
					"color":       2451179,
				},
			}
		} else {
			body["content"] = chunk
		}
		if _, err := PostJSON(ctx, d.client, targetURL, nil, body); err != nil {
			return err
		}
	}
	return nil
}

func (d *DiscordPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := d.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily Discord Test",
		Rendered: &module.RenderedPush{
			Subject:  "UtopiaDaily Discord Test",
			Markdown: "Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "discord webhook delivered")
}
