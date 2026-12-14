package pushers

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type DingTalkPushModule struct {
	client *http.Client
}

func NewDingTalkPushModule() *DingTalkPushModule {
	return &DingTalkPushModule{client: NewDefaultHTTPClient()}
}

func (d *DingTalkPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "dingtalk_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (d *DingTalkPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "webhook_url", Type: "string", DefaultValue: "", SortOrder: 1},
		{Key: "sign_secret", Type: "password", Secret: true, DefaultValue: "", SortOrder: 2},
	}
}

func (d *DingTalkPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (d *DingTalkPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.dingtalk_pusher.name":                    "钉钉群机器人",
			"module.dingtalk_pusher.description":             "通过钉钉自定义群机器人 Webhook 推送 Markdown 新闻简报",
			"module.dingtalk_pusher.config.webhook_url.desc": "机器人 Webhook 地址",
			"module.dingtalk_pusher.config.webhook_url.hint": "钉钉群机器人设置页提供的完整 Webhook 链接",
			"module.dingtalk_pusher.config.sign_secret.desc": "加签密钥",
			"module.dingtalk_pusher.config.sign_secret.hint": "安全设置选择加签模式时对应的 SEC 开头密钥，使用关键词模式可留空",
		},
		"en_US": {
			"module.dingtalk_pusher.name":                    "DingTalk Bot",
			"module.dingtalk_pusher.description":             "Delivers Markdown news digests via DingTalk custom group bot webhooks",
			"module.dingtalk_pusher.config.webhook_url.desc": "Webhook URL",
			"module.dingtalk_pusher.config.webhook_url.hint": "Full Webhook URL provided by DingTalk group bot settings",
			"module.dingtalk_pusher.config.sign_secret.desc": "Signing Secret",
			"module.dingtalk_pusher.config.sign_secret.hint": "Optional HMAC signing secret starting with SEC",
		},
	}
}

func signDingTalkURL(baseURL, secret string) string {
	if strings.TrimSpace(secret) == "" {
		return baseURL
	}
	ts := time.Now().UnixMilli()
	strToSign := fmt.Sprintf("%d\n%s", ts, secret)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(strToSign))
	sign := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	sep := "&"
	if !strings.Contains(baseURL, "?") {
		sep = "?"
	}
	return fmt.Sprintf("%s%stimestamp=%d&sign=%s", baseURL, sep, ts, url.QueryEscape(sign))
}

func (d *DingTalkPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	targetURL := strings.TrimSpace(payload.Recipient)
	if !strings.HasPrefix(targetURL, "http://") && !strings.HasPrefix(targetURL, "https://") {
		targetURL = strings.TrimSpace(cfg.GetString("webhook_url"))
	}
	if targetURL == "" {
		return errors.New("dingtalk webhook_url is empty")
	}
	signedURL := signDingTalkURL(targetURL, cfg.GetString("sign_secret"))

	title := ResolvePushTitle(payload)
	reqBody := map[string]any{
		"msgtype": "markdown",
		"markdown": map[string]any{
			"title": title,
			"text":  ResolvePushMarkdown(payload),
		},
	}
	respBytes, err := PostJSON(ctx, d.client, signedURL, nil, reqBody)
	if err != nil {
		return err
	}
	var dtResp struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	if json.Unmarshal(respBytes, &dtResp) == nil && dtResp.ErrCode != 0 {
		return fmt.Errorf("dingtalk error %d: %s", dtResp.ErrCode, dtResp.ErrMsg)
	}
	return nil
}

func (d *DingTalkPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := d.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily DingTalk Test",
		Rendered: &module.RenderedPush{
			Subject:  "UtopiaDaily DingTalk Test",
			Markdown: "### UtopiaDaily DingTalk Test\n\nConnectivity check succeeded.",
		},
	})
	return TestPushResult(err, "dingtalk message sent")
}
