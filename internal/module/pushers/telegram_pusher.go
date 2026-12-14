package pushers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type TelegramPushModule struct {
	client *http.Client
}

func NewTelegramPushModule() *TelegramPushModule {
	return &TelegramPushModule{client: NewDefaultHTTPClient()}
}

func (t *TelegramPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "telegram_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (t *TelegramPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "bot_token", Type: "password", Secret: true, DefaultValue: "", SortOrder: 1},
		{Key: "default_chat_id", Type: "string", DefaultValue: "", SortOrder: 2},
		{Key: "api_base_url", Type: "string", DefaultValue: "https://api.telegram.org", SortOrder: 3},
		{Key: "parse_mode", Type: "select", DefaultValue: "HTML", Options: []string{"HTML", "Markdown", "plain"}, SortOrder: 4},
		{Key: "disable_web_page_preview", Type: "bool", DefaultValue: "true", SortOrder: 5},
	}
}

func (t *TelegramPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (t *TelegramPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.telegram_pusher.name":                                 "Telegram 机器人推送",
			"module.telegram_pusher.description":                          "通过 Telegram 官方 Bot API 向指定用户、群组或频道投递新闻摘要",
			"module.telegram_pusher.config.bot_token.desc":                "Bot Token",
			"module.telegram_pusher.config.bot_token.hint":                "从 BotFather 获取的 Telegram 机器人访问密钥",
			"module.telegram_pusher.config.default_chat_id.desc":          "默认 Chat ID",
			"module.telegram_pusher.config.default_chat_id.hint":          "个人任务接收目标为空时使用的默认聊天 ID 或频道用户名",
			"module.telegram_pusher.config.api_base_url.desc":             "Bot API 地址",
			"module.telegram_pusher.config.api_base_url.hint":             "默认官方地址为 https://api.telegram.org，支持自建反代地址",
			"module.telegram_pusher.config.parse_mode.desc":               "消息格式模式",
			"module.telegram_pusher.config.parse_mode.hint":               "选择 HTML、Markdown 或纯文本格式发送",
			"module.telegram_pusher.config.disable_web_page_preview.desc": "禁用链接预览卡片",
			"module.telegram_pusher.config.disable_web_page_preview.hint": "避免多条新闻链接展开占满聊天屏幕",
		},
		"en_US": {
			"module.telegram_pusher.name":                                 "Telegram Bot",
			"module.telegram_pusher.description":                          "Delivers news digests via the official Telegram Bot API",
			"module.telegram_pusher.config.bot_token.desc":                "Bot Token",
			"module.telegram_pusher.config.bot_token.hint":                "Telegram bot token issued by BotFather",
			"module.telegram_pusher.config.default_chat_id.desc":          "Default Chat ID",
			"module.telegram_pusher.config.default_chat_id.hint":          "Fallback chat ID or channel username when task target is empty",
			"module.telegram_pusher.config.api_base_url.desc":             "API Base URL",
			"module.telegram_pusher.config.api_base_url.hint":             "Defaults to https://api.telegram.org; custom reverse proxies supported",
			"module.telegram_pusher.config.parse_mode.desc":               "Parse Mode",
			"module.telegram_pusher.config.parse_mode.hint":               "Choose HTML, Markdown, or plain text formatting",
			"module.telegram_pusher.config.disable_web_page_preview.desc": "Disable Link Preview",
			"module.telegram_pusher.config.disable_web_page_preview.hint": "Prevent inline link preview cards from cluttering digest messages",
		},
	}
}

func escapeTelegramHTML(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

func (t *TelegramPushModule) formatHTMLDigest(payload module.PushPayload) string {
	var b strings.Builder
	b.WriteString("<b>")
	b.WriteString(escapeTelegramHTML(ResolvePushTitle(payload)))
	b.WriteString("</b>\n\n")
	for idx, a := range payload.Articles {
		b.WriteString(fmt.Sprintf("%d. <b>%s</b>", idx+1, escapeTelegramHTML(strings.TrimSpace(a.Title))))
		if a.SourceName != "" {
			b.WriteString(" · <i>")
			b.WriteString(escapeTelegramHTML(strings.TrimSpace(a.SourceName)))
			b.WriteString("</i>")
		}
		b.WriteString("\n")
		if s := strings.TrimSpace(a.Summary); s != "" {
			b.WriteString(escapeTelegramHTML(s))
			b.WriteString("\n")
		}
		if u := strings.TrimSpace(a.ExternalURL); u != "" {
			b.WriteString(fmt.Sprintf(`<a href="%s">%s</a>`, escapeTelegramHTML(u), escapeTelegramHTML(u)))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}
	if len(payload.Articles) == 0 && payload.Rendered != nil && strings.TrimSpace(payload.Rendered.Text) != "" {
		b.WriteString(escapeTelegramHTML(payload.Rendered.Text))
	}
	return strings.TrimSpace(b.String())
}

func (t *TelegramPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	token := strings.TrimSpace(cfg.GetString("bot_token"))
	if token == "" {
		return errors.New("telegram bot_token is empty")
	}
	chatID := strings.TrimSpace(payload.Recipient)
	if chatID == "" || strings.Contains(chatID, "@") && !strings.HasPrefix(chatID, "@") {
		chatID = strings.TrimSpace(cfg.GetString("default_chat_id"))
	}
	if chatID == "" {
		return errors.New("telegram chat_id is empty")
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.GetString("api_base_url")), "/")
	if baseURL == "" {
		baseURL = "https://api.telegram.org"
	}
	mode := strings.TrimSpace(cfg.GetString("parse_mode"))
	var bodyText string
	var sendMode string
	switch strings.ToUpper(mode) {
	case "PLAIN":
		bodyText = ResolvePushText(payload)
	case "MARKDOWN":
		bodyText = ResolvePushMarkdown(payload)
		sendMode = "Markdown"
	default:
		bodyText = t.formatHTMLDigest(payload)
		sendMode = "HTML"
	}

	endpoint := fmt.Sprintf("%s/bot%s/sendMessage", baseURL, token)
	disablePreview := cfg.GetBool("disable_web_page_preview")
	for _, chunk := range SplitRunes(bodyText, 3800) {
		reqBody := map[string]any{
			"chat_id":                  chatID,
			"text":                     chunk,
			"disable_web_page_preview": disablePreview,
		}
		if sendMode != "" {
			reqBody["parse_mode"] = sendMode
		}
		respBytes, err := PostJSON(ctx, t.client, endpoint, nil, reqBody)
		if err != nil {
			return err
		}
		var tgResp struct {
			OK          bool   `json:"ok"`
			Description string `json:"description"`
		}
		if json.Unmarshal(respBytes, &tgResp) == nil && !tgResp.OK {
			return fmt.Errorf("telegram error: %s", tgResp.Description)
		}
	}
	return nil
}

func (t *TelegramPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := t.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily Telegram Test",
		Rendered: &module.RenderedPush{
			Subject:  "UtopiaDaily Telegram Test",
			Markdown: "*UtopiaDaily Telegram Test*\nConnectivity check succeeded.",
			Text:     "UtopiaDaily Telegram Test: Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "telegram message sent")
}
