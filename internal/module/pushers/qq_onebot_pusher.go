package pushers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type QQOneBotPushModule struct {
	client *http.Client
}

func NewQQOneBotPushModule() *QQOneBotPushModule {
	return &QQOneBotPushModule{client: NewDefaultHTTPClient()}
}

func (q *QQOneBotPushModule) Meta() module.Metadata {
	return module.Metadata{
		ID:      "qq_onebot_pusher",
		Kind:    module.KindPush,
		Source:  module.SourceBuiltIn,
		Runtime: "builtin",
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (q *QQOneBotPushModule) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "api_url", Type: "string", DefaultValue: "http://127.0.0.1:5700", SortOrder: 1},
		{Key: "access_token", Type: "password", Secret: true, DefaultValue: "", SortOrder: 2},
		{Key: "target_type", Type: "select", DefaultValue: "private", Options: []string{"private", "group"}, SortOrder: 3},
		{Key: "default_target_id", Type: "string", DefaultValue: "", SortOrder: 4},
	}
}

func (q *QQOneBotPushModule) Tasks() []module.TaskSpec {
	return nil
}

func (q *QQOneBotPushModule) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.qq_onebot_pusher.name":                          "QQ 机器人 OneBot",
			"module.qq_onebot_pusher.description":                   "通过标准 OneBot v11 HTTP 接口向 QQ 好友或 QQ 群推送新闻摘要",
			"module.qq_onebot_pusher.config.api_url.desc":           "OneBot HTTP 地址",
			"module.qq_onebot_pusher.config.api_url.hint":           "NapCat、LLOneBot 或 go-cqhttp 等实现的 HTTP 接口基址",
			"module.qq_onebot_pusher.config.access_token.desc":      "Access Token",
			"module.qq_onebot_pusher.config.access_token.hint":      "OneBot 接口鉴权密钥，未启用可留空",
			"module.qq_onebot_pusher.config.target_type.desc":       "默认接收类型",
			"module.qq_onebot_pusher.config.target_type.hint":       "个人目标填写 group:群号 或 private:QQ号 时自动覆盖该类型",
			"module.qq_onebot_pusher.config.default_target_id.desc": "默认 QQ 号或群号",
			"module.qq_onebot_pusher.config.default_target_id.hint": "个人任务接收目标为空时使用的默认数字 ID",
		},
		"en_US": {
			"module.qq_onebot_pusher.name":                          "QQ Bot OneBot",
			"module.qq_onebot_pusher.description":                   "Sends news digests to QQ private chats or groups via standard OneBot v11 HTTP API",
			"module.qq_onebot_pusher.config.api_url.desc":           "OneBot HTTP Base URL",
			"module.qq_onebot_pusher.config.api_url.hint":           "Base HTTP endpoint of your OneBot v11 service such as NapCat or LLOneBot",
			"module.qq_onebot_pusher.config.access_token.desc":      "Access Token",
			"module.qq_onebot_pusher.config.access_token.hint":      "Optional Bearer token configured on your OneBot HTTP server",
			"module.qq_onebot_pusher.config.target_type.desc":       "Default Target Type",
			"module.qq_onebot_pusher.config.target_type.hint":       "Select private or group; recipient strings prefixed with group: or private: override this",
			"module.qq_onebot_pusher.config.default_target_id.desc": "Default QQ or Group ID",
			"module.qq_onebot_pusher.config.default_target_id.hint": "Numeric QQ user ID or group ID used when task recipient is empty",
		},
	}
}

func resolveOneBotTarget(cfg module.ConfigAccessor, recipient string) (string, int64, error) {
	tType := strings.ToLower(strings.TrimSpace(cfg.GetString("target_type")))
	if tType != "group" {
		tType = "private"
	}
	raw := strings.TrimSpace(recipient)
	if strings.HasPrefix(strings.ToLower(raw), "group:") {
		tType = "group"
		raw = strings.TrimSpace(raw[6:])
	} else if strings.HasPrefix(strings.ToLower(raw), "private:") {
		tType = "private"
		raw = strings.TrimSpace(raw[8:])
	} else if raw == "" || strings.Contains(raw, "@") {
		raw = strings.TrimSpace(cfg.GetString("default_target_id"))
	}
	if raw == "" {
		return "", 0, errors.New("qq target id is empty")
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return "", 0, fmt.Errorf("invalid numeric qq target id: %s", raw)
	}
	return tType, id, nil
}

func (q *QQOneBotPushModule) Push(ctx context.Context, _ string, cfg module.ConfigAccessor, payload module.PushPayload) error {
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.GetString("api_url")), "/")
	if baseURL == "" {
		return errors.New("onebot api_url is empty")
	}
	tType, targetID, err := resolveOneBotTarget(cfg, payload.Recipient)
	if err != nil {
		return err
	}
	headers := map[string]string{}
	if tok := strings.TrimSpace(cfg.GetString("access_token")); tok != "" {
		headers["Authorization"] = "Bearer " + tok
	}

	endpoint := baseURL + "/send_private_msg"
	idField := "user_id"
	if tType == "group" {
		endpoint = baseURL + "/send_group_msg"
		idField = "group_id"
	}

	for _, chunk := range SplitRunes(ResolvePushText(payload), 2500) {
		body := map[string]any{
			idField:   targetID,
			"message": chunk,
		}
		respBytes, err := PostJSON(ctx, q.client, endpoint, headers, body)
		if err != nil {
			return err
		}
		var obResp struct {
			Status  string `json:"status"`
			RetCode int    `json:"retcode"`
			Message string `json:"message"`
		}
		if json.Unmarshal(respBytes, &obResp) == nil && obResp.RetCode != 0 {
			return fmt.Errorf("onebot retcode %d: %s", obResp.RetCode, obResp.Message)
		}
	}
	return nil
}

func (q *QQOneBotPushModule) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	err := q.Push(ctx, "test", cfg, module.PushPayload{
		Title: "UtopiaDaily OneBot Test",
		Rendered: &module.RenderedPush{
			Subject: "UtopiaDaily OneBot Test",
			Text:    "UtopiaDaily OneBot Test: Connectivity check succeeded.",
		},
	})
	return TestPushResult(err, "onebot message sent")
}
