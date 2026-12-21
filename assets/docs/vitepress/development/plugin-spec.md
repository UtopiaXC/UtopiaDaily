# 插件规范

外部抓取插件位于 `data/plugins/scrapers/<id>/`，外部推送插件位于 `data/plugins/push/<id>/`。核心通过标准输入输出 JSON 协议调用插件，完全解耦业务逻辑及界面渲染。

## 运行时环境

| 运行时 | `runtime` 值 | 依赖文件 | 执行方式 |
| --- | --- | --- | --- |
| Python 3 | `python` | `requirements.txt` 或 `pyproject.toml` | 通过 `uv` 或 `python -m venv` 创建独立 `.venv` |
| Node.js | `node` | `package.json` | 通过 `npm ci` 或 `npm install` 安装独立 `node_modules` |
| TypeScript | `typescript` | `package.json` | 通过本地 `tsx` 或 Node.js 22.6 及以上原生类型擦除运行 |

若 `manifest.json` 省略 `runtime`，核心会根据 `entry`、`command` 或依赖文件自动推断。

## `manifest.json` 完整结构

```json
{
  "id": "example_ts_scraper",
  "kind": "scraper",
  "runtime": "typescript",
  "entry": "index.ts",
  "version": "1.0.0",
  "author": "Author",
  "configs": [
    {
      "key": "feed_url",
      "type": "string",
      "default_value": "https://example.com/feed.xml",
      "sort_order": 1
    },
    {
      "key": "channels",
      "type": "multiselect",
      "options": ["tech", "science", "design"],
      "default_items": ["tech"],
      "sort_order": 2
    },
    {
      "key": "max_items",
      "type": "int",
      "default_value": "20",
      "sort_order": 3
    }
  ],
  "tasks": [
    {
      "key": "fetch_latest",
      "default_cron": "0 */2 * * *",
      "default_enabled": false
    }
  ]
}
```

字段要点：

- 入口字段二选一：推荐使用 `entry`，也可使用 `command` 数组如 `["python3", "main.py"]`。
- 推送插件 `"kind": "push"` 应省略 `tasks`，推送计划由用户在 `我的推送` 页面自行配置。
- 支持的配置字段类型：`string`、`int`、`bool`、`select`、`multiselect`、`password`、`array`。
- `multiselect` 使用 `options` 及 `default_items` 字符串数组，可选在语言包中定义 `module.<id>.config.<field_key>.option.<option_value>` 本地化标签。

## 配置字段扩展属性

`configs[]` 支持以下高级交互能力：

- `display_separator`：如 `"|"`，将 `array` 字符串 `<raw>|<label>` 渲染为可读徽章 `<label>` 并保留原始值。
- `resolve_action`：添加数组项时触发 `action:<resolve_action>`，请求载荷为 `{ "value": "<input>", "field": "<key>" }`，返回 `data.item` 或 `<raw><sep><name>`。
- `suggestions`：静态自动补全候选列表，元素为字符串或 `{ "value", "label", "description" }`。
- `suggest_action`：聚焦或输入时动态调用插件动作，传入 `{ "field_key": "<key>", "query": "<text>" }`，返回 `{ "status": "ok", "data": { "suggestions": [...] } }`。
- `visible_when`：条件显示规则 `{ "field", "operator", "value", "values", "all", "any" }`，操作符支持 `equals`、`not_equals`、`in`、`not_in`、`contains`、`not_contains`、`empty`、`not_empty`。
- `item_configs`：为 `select`、`multiselect`、`array` 中每个启用项单独配置嵌套子字段。
- `option_configs`：键为选项值，值为 `ConfigFieldSpec[]`。子配置以 `<field_key>__options` 形式持久化并传回插件，例如 `{ "optA": { "subKey": "val" } }`。
- `actions`：在 `array` 输入框旁渲染内联按钮，支持 `key`、`icon`、`variant`、`result_mode`、`target_field`、`poll_action`、`ui_entry`。

## 内置分类方案 `taxonomy`

面向垂直领域的抓取插件可在 `manifest.json` 内嵌可选的 `taxonomy` 对象。安装或同步插件时，核心会自动注册三级 `TagProfile` 并关联为该模块初始分类策略：

```json
{
  "taxonomy": {
    "name": "Custom Module Taxonomy",
    "name_i18n": {
      "zh_CN": "模块内置分类",
      "en_US": "Custom Module Taxonomy"
    },
    "description": "Tailored 3-tier classification rules for this source",
    "description_i18n": {
      "zh_CN": "针对该信息源定制的三级分类方案",
      "en_US": "Tailored 3-tier classification rules for this source"
    },
    "groups": [
      {
        "name": "Format",
        "name_i18n": { "zh_CN": "内容形态", "en_US": "Format" },
        "selection_mode": "single",
        "max_results": 1,
        "tags": [
          {
            "name": "Review",
            "name_i18n": { "zh_CN": "评测", "en_US": "Review" },
            "priority": 10,
            "keywords": ["review", "benchmark"],
            "keywords_i18n": {
              "zh_CN": ["评测", "体验", "对比"],
              "en_US": ["review", "benchmark", "hands-on"]
            }
          }
        ]
      }
    ]
  }
}
```

## UI 槽位及沙箱面板

插件可通过 `slots` 声明自定义按钮、二维码登录流程及嵌入式沙箱 HTML 面板，无需改动管理后台核心代码：

```json
{
  "slots": [
    {
      "key": "qr_login",
      "slot": "header",
      "type": "button",
      "icon": "qr_code_2",
      "variant": "accent",
      "action": "qr_login",
      "result_mode": "qrcode",
      "poll_action": "qr_poll"
    },
    {
      "key": "status_banner",
      "slot": "config_top",
      "type": "ui",
      "ui_entry": "ui/panel.html",
      "height": "180px"
    }
  ]
}
```

槽位挂载位置 `slot`：`header`、`config_toolbar`、`config_top`、`config_bottom`、`detail_top`、`detail_bottom`、`none`。设为 `none` 时仅作为隐藏 RPC 动作供自定义面板调用。

按钮风格 `variant`：`default`、`primary`、`accent`、`danger`。

动作结果模式 `result_mode`：

- `toast`：弹出通知消息。
- `qrcode`：渲染 `data.url` 二维码弹窗，每 2 秒轮询 `poll_action` 并携带 `{ "qrcode_key": data.qrcode_key }`，识别 `waiting`、`scanned`、`expired`、`confirmed` 状态，并在确认后自动保存返回的 `config_patch`。
- `modal`：弹出结果窗口，展示 `title`、`desc`、`message`、可选 `details` 数组及 `url` 链接。
- `custom_ui`：在弹窗中打开 `ui_entry` 沙箱页面。
- `merge_array`：将 `data.items` 去重合并进 `target_field`。
- `patch_config`：将 `data.config_patch` 直接写回配置表单并持久化。

自定义 HTML 面板存放于插件目录 `ui/` 下，通过 `/plugins/<kind>/<id>/ui/<file>` 在 `<iframe sandbox="allow-scripts allow-popups">` 中只读加载，使用 `postMessage` 通信：

- 面板发送至宿主：
  - `{ type: "utopia:slot-ready" }`
  - `{ type: "utopia:slot-resize", payload: { height: 240 } }`，高度范围 60 至 900 像素
  - `{ type: "utopia:slot-action", payload: { requestId: "1", action: "<key>", payload: {} } }`
  - `{ type: "utopia:slot-patch-config", payload: { patch: { key: "value" } } }`
  - `{ type: "utopia:slot-toast", payload: { message: "Saved", level: "success" } }`
  - `{ type: "utopia:slot-close" }`
- 宿主发送至面板：
  - `{ type: "utopia:slot-init", payload: { moduleId, kind, slotKey, config, locale, darkMode } }`，不包含密钥字段
  - `{ type: "utopia:slot-action-result", payload: { requestId, ok, data, error } }`

## 本地化键名约定

在 `locales/zh_CN.json`、`locales/en_US.json` 等文件中使用以下键名：

- 模块槽位：`module.<id>.slot.<slot_key>.label`，以及弹窗可选 `.title`、`.desc`、`.refresh`。
- 字段内联按钮：`module.<id>.config.<field_key>.action.<action_key>.label`。
- 下拉及多选选项：`module.<id>.config.<field_key>.option.<value>`。
- 关联子字段：`module.<id>.config.<field_key>.sub.<sub_key>.desc` 及 `.hint`。

## 标准输入输出执行协议

核心调用插件子进程时通过 `stdin` 传入单个 JSON 对象：

```json
{
  "task_id": "fetch_latest",
  "config": {},
  "payload": {},
  "context": {
    "timezone": "Asia/Tokyo",
    "utc_offset_seconds": 32400,
    "now_iso": "2026-12-21T13:30:00+09:00"
  }
}
```

子进程同时接收环境变量：`TZ`、`UTOPIA_TIMEZONE`、`UTOPIA_UTC_OFFSET_SECONDS`、`UTOPIA_TASK_TIMEOUT`。

特殊 `task_id` 约定：

- `"test"`：连通性测试。推送插件可能在 `config` 中附带 `test_recipient`。
- `"action:<action_key>"`：UI 槽位或自动补全动作，前端参数位于 `payload`。

对于推送投递，`config` 会额外包含 `recipient`、`title`、`theme_id`、`articles` 以及主题引擎预渲染生成的 `rendered` 对象，内含 `subject`、`html`、`markdown`、`text`。

插件必须在 `stdout` 输出单个 JSON 对象：

```json
{
  "status": "success",
  "data": [],
  "message": "ok"
}
```

`status` 支持 `success`、`ok`、`failed`。调试日志请输出至 `stderr`，核心会将其记录至服务日志而不干扰 JSON 解析。

## 完整示例：Python 抓取插件

目录结构：

```text
data/plugins/scrapers/hacker_demo/
├── manifest.json
├── main.py
└── locales/
    ├── zh_CN.json
    └── en_US.json
```

`manifest.json`：

```json
{
  "id": "hacker_demo",
  "kind": "scraper",
  "runtime": "python",
  "entry": "main.py",
  "version": "1.0.0",
  "author": "Community",
  "configs": [
    {
      "key": "limit",
      "type": "int",
      "default_value": "10",
      "sort_order": 1
    }
  ],
  "tasks": [
    {
      "key": "fetch_top",
      "default_cron": "0 */2 * * *",
      "default_enabled": true
    }
  ]
}
```

`locales/zh_CN.json`：

```json
{
  "module.hacker_demo.name": "HN 示例抓取器",
  "module.hacker_demo.description": "通过 Hacker News 官方公开 API 拉取头条文章",
  "module.hacker_demo.config.limit.desc": "抓取条数",
  "module.hacker_demo.config.limit.hint": "单次拉取的最大文章数量",
  "module.hacker_demo.task.fetch_top.name": "拉取头条"
}
```

`main.py`：

```python
import datetime
import json
import sys
import urllib.request


def fetch_json(url: str, timeout: int = 15):
    req = urllib.request.Request(url, headers={"User-Agent": "UtopiaDaily-Demo/1.0"})
    with urllib.request.urlopen(req, timeout=timeout) as resp:
        return json.loads(resp.read().decode("utf-8"))


def handle_fetch(limit: int):
    ids = fetch_json("https://hacker-news.firebaseio.com/v0/topstories.json")[:limit]
    items = []
    for item_id in ids:
        story = fetch_json(f"https://hacker-news.firebaseio.com/v0/item/{item_id}.json")
        if not story or not story.get("title"):
            continue
        ts = story.get("time")
        released = (
            datetime.datetime.fromtimestamp(ts, tz=datetime.timezone.utc).isoformat()
            if ts
            else datetime.datetime.now(tz=datetime.timezone.utc).isoformat()
        )
        items.append(
            {
                "unique_id": str(story["id"]),
                "title": story["title"],
                "summary": f"Score: {story.get('score', 0)}, Comments: {story.get('descendants', 0)}",
                "content": story.get("text", ""),
                "author": story.get("by", ""),
                "source": "Hacker News",
                "from_url": story.get("url") or f"https://news.ycombinator.com/item?id={story['id']}",
                "datetime_released": released,
            }
        )
    return items


def main():
    raw = sys.stdin.read()
    req = json.loads(raw) if raw.strip() else {}
    task_id = req.get("task_id", "")
    config = req.get("config", {})
    limit = int(config.get("limit", 10) or 10)

    try:
        if task_id == "test":
            _ = fetch_json("https://hacker-news.firebaseio.com/v0/topstories.json", timeout=10)[:1]
            print(json.dumps({"status": "success", "message": "API reachable"}, ensure_ascii=False))
            return

        articles = handle_fetch(max(1, min(limit, 50)))
        print(
            json.dumps(
                {"status": "success", "data": articles, "message": f"fetched {len(articles)} items"},
                ensure_ascii=False,
            )
        )
    except Exception as exc:
        print(f"hacker_demo error: {exc}", file=sys.stderr)
        print(json.dumps({"status": "failed", "message": str(exc)}, ensure_ascii=False))


if __name__ == "__main__":
    main()
```

## 完整示例：Python 推送插件

目录结构：

```text
data/plugins/push/webhook_demo/
├── manifest.json
└── main.py
```

`manifest.json`：

```json
{
  "id": "webhook_demo",
  "kind": "push",
  "runtime": "python",
  "entry": "main.py",
  "version": "1.0.0",
  "author": "Community",
  "configs": [
    {
      "key": "webhook_url",
      "type": "string",
      "default_value": "",
      "sort_order": 1
    },
    {
      "key": "auth_header",
      "type": "password",
      "default_value": "",
      "sort_order": 2
    }
  ]
}
```

`main.py`：

```python
import json
import sys
import urllib.request


def post_json(url: str, payload: dict, auth_header: str = ""):
    data = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    headers = {"Content-Type": "application/json; charset=utf-8"}
    if auth_header:
        headers["Authorization"] = auth_header
    req = urllib.request.Request(url, data=data, headers=headers, method="POST")
    with urllib.request.urlopen(req, timeout=15) as resp:
        return resp.status


def main():
    raw = sys.stdin.read()
    req = json.loads(raw) if raw.strip() else {}
    task_id = req.get("task_id", "")
    config = req.get("config", {})
    url = str(config.get("webhook_url", "")).strip() or str(config.get("recipient", "")).strip()
    auth_header = str(config.get("auth_header", "")).strip()

    if not url:
        print(json.dumps({"status": "failed", "message": "webhook_url is empty"}, ensure_ascii=False))
        return

    try:
        if task_id == "test":
            code = post_json(url, {"type": "test", "message": "Utopia Daily webhook test"}, auth_header)
            print(json.dumps({"status": "success", "message": f"HTTP {code}"}, ensure_ascii=False))
            return

        rendered = config.get("rendered") or {}
        payload = {
            "title": config.get("title", "Daily Digest"),
            "subject": rendered.get("subject", config.get("title", "Daily Digest")),
            "markdown": rendered.get("markdown", ""),
            "text": rendered.get("text", ""),
            "article_count": len(config.get("articles") or []),
        }
        code = post_json(url, payload, auth_header)
        print(json.dumps({"status": "success", "message": f"delivered HTTP {code}"}, ensure_ascii=False))
    except Exception as exc:
        print(f"webhook_demo error: {exc}", file=sys.stderr)
        print(json.dumps({"status": "failed", "message": str(exc)}, ensure_ascii=False))


if __name__ == "__main__":
    main()
```
