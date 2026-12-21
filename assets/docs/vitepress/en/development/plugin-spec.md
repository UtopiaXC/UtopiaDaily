# Plugin Specification

External scraper plugins live under `data/plugins/scrapers/<id>/`, and external push plugins live under `data/plugins/push/<id>/`. Core invokes plugins over a stdio JSON contract, decoupling business logic from host UI.

## Runtimes

| Runtime | `runtime` Value | Dependency File | Execution Behavior |
| --- | --- | --- | --- |
| Python 3 | `python` | `requirements.txt` or `pyproject.toml` | Isolated `.venv` managed via `uv` or `python -m venv` |
| Node.js | `node` | `package.json` | Isolated `node_modules` installed via `npm ci` or `npm install` |
| TypeScript | `typescript` | `package.json` | Executed via local `tsx` or Node.js 22.6+ native type stripping |

If `runtime` is omitted, core infers it from `entry`, `command`, or dependency files.

## Full `manifest.json` Example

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

Key notes:

- Provide either `entry` (preferred) or `command` such as `["python3", "main.py"]`.
- Push plugins (`"kind": "push"`) should omit `tasks`; schedules belong to each user's personal subscriptions.
- Supported field types: `string`, `int`, `bool`, `select`, `multiselect`, `password`, `array`.
- `multiselect` stores string slices using `options` and `default_items`, optionally reading localized labels from `module.<id>.config.<field_key>.option.<option_value>`.

## Config Field Extensions

- `display_separator` (e.g. `"|"`): splits `<raw>|<label>` array strings into readable badges.
- `resolve_action`: invokes `action:<resolve_action>` with `{ "value": "<input>", "field": "<key>" }` when adding an item.
- `suggestions`: static autocomplete options as strings or `{ "value", "label", "description" }`.
- `suggest_action`: dynamic action invoked on focus/input with `{ "field_key": "<key>", "query": "<text>" }`.
- `visible_when`: conditional rule `{ "field", "operator", "value", "values", "all", "any" }` with operators `equals`, `not_equals`, `in`, `not_in`, `contains`, `not_contains`, `empty`, `not_empty`.
- `item_configs`: nested sub-fields per active `select`, `multiselect`, or `array` item.
- `option_configs`: map of `<option_value> -> ConfigFieldSpec[]` persisted under `<field_key>__options`.
- `actions`: inline buttons beside an `array` input (`key`, `icon`, `variant`, `result_mode`, `target_field`, `poll_action`, `ui_entry`).

## Optional Built-in Taxonomy

Specialized scrapers may bundle a `taxonomy` block inside `manifest.json`:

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

## UI Slots & Sandboxed Panels

Declare custom buttons, QR login modals, or embedded HTML/JS widgets inside `slots`:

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

Mount locations: `header`, `config_toolbar`, `config_top`, `config_bottom`, `detail_top`, `detail_bottom`, or `none` (hidden RPC).

Button variants: `default`, `primary`, `accent`, `danger`.

Result modes:

- `toast`: notification message.
- `qrcode`: modal rendering `data.url`, polling `poll_action` every 2s with `{ "qrcode_key": data.qrcode_key }`, recognizing `waiting`, `scanned`, `expired`, `confirmed`, and auto-saving `config_patch`.
- `modal`: modal displaying `title`, `desc`, `message`, `details`, and `url`.
- `custom_ui`: modal hosting `ui_entry` inside a sandboxed iframe.
- `merge_array`: merges unique values from `data.items` into `target_field`.
- `patch_config`: saves `data.config_patch` directly into plugin config.

Sandboxed assets under `ui/` load at `/plugins/<kind>/<id>/ui/<file>` inside `<iframe sandbox="allow-scripts allow-popups">` and communicate via `postMessage`:

- Widget to host: `utopia:slot-ready`, `utopia:slot-resize` (60–900px), `utopia:slot-action`, `utopia:slot-patch-config`, `utopia:slot-toast`, `utopia:slot-close`.
- Host to widget: `utopia:slot-init` (secret fields stripped) and `utopia:slot-action-result`.

## Stdio Execution Contract

Core sends one JSON line to `stdin`:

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

Environment variables passed to the subprocess: `TZ`, `UTOPIA_TIMEZONE`, `UTOPIA_UTC_OFFSET_SECONDS`, and `UTOPIA_TASK_TIMEOUT`.

- Connection test invokes `"task_id": "test"`.
- Slot and suggest actions invoke `"task_id": "action:<action_key>"` with arguments in `payload`.
- Push delivery populates `config` with `recipient`, `title`, `theme_id`, `articles`, and pre-rendered `rendered` (`subject`, `html`, `markdown`, `text`).

Plugins must write one JSON object to `stdout`:

```json
{
  "status": "success",
  "data": [],
  "message": "ok"
}
```

Valid `status` values: `success`, `ok`, `failed`. Write logs to `stderr`.

## Complete Example: Python Scraper Plugin

Directory layout:

```text
data/plugins/scrapers/hacker_demo/
├── manifest.json
├── main.py
└── locales/
    ├── zh_CN.json
    └── en_US.json
```

`manifest.json`:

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

`locales/en_US.json`:

```json
{
  "module.hacker_demo.name": "HN Demo Scraper",
  "module.hacker_demo.description": "Fetches top stories via the official Hacker News API",
  "module.hacker_demo.config.limit.desc": "Item Limit",
  "module.hacker_demo.config.limit.hint": "Maximum number of stories per run",
  "module.hacker_demo.task.fetch_top.name": "Fetch Top Stories"
}
```

`main.py`:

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

## Complete Example: Python Push Plugin

`manifest.json`:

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

`main.py`:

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
