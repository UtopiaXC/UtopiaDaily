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

type BarkPushModule struct {
	client *http.Client
}

func NewBarkPushModule() *BarkPushModule {
	return &BarkPushModule{client: NewDefaultHTTPClient()}
}

func (b *BarkPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "bark_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (b *BarkPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "server_url", Type: "string", DefaultValue: "https://api.day.app", SortOrder: 1},
		{Key: "device_key", Type: "password", Secret: true, DefaultValue: "", SortOrder: 2},
		{Key: "group", Type: "string", DefaultValue: "UtopiaDaily", SortOrder: 3},
		{Key: "sound", Type: "string", DefaultValue: "", SortOrder: 4},
		{Key: "level", Type: "select", DefaultValue: "active", Options: []string{"active", "timeSensitive", "passive"}, SortOrder: 5},
	}
}

func (b *BarkPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (b *BarkPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.bark_pusher.name":                   "Bark iOS 推送",
			"module.bark_pusher.description":            "通过 Bark 官方或自托管服务器向 iPhone 与 iPad 发送 APNs 原生系统通知",
			"module.bark_pusher.config.server_url.desc": "Bark 服务器地址",
			"module.bark_pusher.config.server_url.hint": "默认官方服务 https://api.day.app，也可填写自建 Bark 服务基址",
			"module.bark_pusher.config.device_key.desc": "默认设备 Key",
			"module.bark_pusher.config.device_key.hint": "Bark App 中展示的设备 Key，个人任务接收目标留空时使用",
			"module.bark_pusher.config.group.desc":      "通知分组",
			"module.bark_pusher.config.group.hint":      "在 iOS 通知中心内自动归类的分组名称",
			"module.bark_pusher.config.sound.desc":      "提示音名称",
			"module.bark_pusher.config.sound.hint":      "可选 Bark 内置铃声名称，留空使用系统默认提示音",
			"module.bark_pusher.config.level.desc":      "通知时效级别",
			"module.bark_pusher.config.level.hint":      "选择 active、timeSensitive 或 passive",
		},
		"en_US": {
			"module.bark_pusher.name":                   "Bark iOS Push",
			"module.bark_pusher.description":            "Sends native APNs notifications to iOS and iPadOS devices via Bark",
			"module.bark_pusher.config.server_url.desc": "Bark Server URL",
			"module.bark_pusher.config.server_url.hint": "Defaults to https://api.day.app or your self-hosted Bark server",
			"module.bark_pusher.config.device_key.desc": "Default Device Key",
			"module.bark_pusher.config.device_key.hint": "Device key from the Bark iOS app used when task target is blank",
			"module.bark_pusher.config.group.desc":      "Notification Group",
			"module.bark_pusher.config.group.hint":      "Group identifier for stacking alerts in iOS Notification Center",
			"module.bark_pusher.config.sound.desc":      "Notification Sound",
			"module.bark_pusher.config.sound.hint":      "Optional Bark alert sound name",
			"module.bark_pusher.config.level.desc":      "Interruption Level",
			"module.bark_pusher.config.level.hint":      "Select active, timeSensitive, or passive delivery priority",
		},
	}
}

func (b *BarkPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	serverURL := strings.TrimRight(strings.TrimSpace(cfg.GetString("server_url")), "/")
	if serverURL == "" {
		serverURL = "https://api.day.app"
	}
	deviceKey := strings.TrimSpace(payload.Recipient)
	if deviceKey == "" || strings.Contains(deviceKey, "@") {
		deviceKey = strings.TrimSpace(cfg.GetString("device_key"))
	}
	if deviceKey == "" {
		return errors.New("bark device_key is empty")
	}

	reqBody := map[string]any{
		"device_key": deviceKey,
		"title":      ResolvePushTitle(payload),
		"body":       ResolvePushText(payload),
	}
	if grp := strings.TrimSpace(cfg.GetString("group")); grp != "" {
		reqBody["group"] = grp
	}
	if snd := strings.TrimSpace(cfg.GetString("sound")); snd != "" {
		reqBody["sound"] = snd
	}
	if lvl := strings.TrimSpace(cfg.GetString("level")); lvl != "" {
		reqBody["level"] = lvl
	}

	respBytes, err := PostJSON(ctx, b.client, serverURL+"/push", nil, reqBody)
	if err != nil {
		return err
	}
	var bkResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	}
	if json.Unmarshal(respBytes, &bkResp) == nil && bkResp.Code != 200 {
		return fmt.Errorf("bark error %d: %s", bkResp.Code, bkResp.Message)
	}
	return nil
}

func (b *BarkPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := b.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily Bark Test",
		Rendered: &module.RenderedPush{
			Subject: "UtopiaDaily Bark Test",
			Text:    "Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "bark notification sent")
}
