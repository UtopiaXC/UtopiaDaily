import html
import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.error
import urllib.request


def as_bool(v, default=False):
    if isinstance(v, bool):
        return v
    if v is None:
        return default
    return str(v).strip().lower() in ("true", "1", "yes")


def split_chunks(text, max_len=3600):
    text = text.strip()
    if len(text) <= max_len:
        return [text] if text else [""]
    parts = []
    cur = []
    cur_len = 0
    for line in text.splitlines(True):
        if cur_len + len(line) > max_len and cur:
            parts.append("".join(cur).strip())
            cur = []
            cur_len = 0
        cur.append(line)
        cur_len += len(line)
    if cur:
        parts.append("".join(cur).strip())
    return parts


def build_html(cfg):
    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    articles = cfg.get("articles") or []
    lines = [f"<b>{html.escape(title)}</b>", ""]
    for idx, a in enumerate(articles, 1):
        at = html.escape(str(a.get("Title") or a.get("title") or "").strip())
        src = html.escape(str(a.get("SourceName") or a.get("source") or "").strip())
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(f'{idx}. <a href="{html.escape(url)}">{at}</a>' + (f" [{src}]" if src else ""))
        else:
            lines.append(f"{idx}. {at}" + (f" [{src}]" if src else ""))
        summary = str(a.get("Summary") or a.get("summary") or "").strip()
        if summary:
            lines.append(html.escape(summary[:220]))
        lines.append("")
    return "\n".join(lines).strip()


def build_markdown(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("markdown") or "").strip():
        return str(rendered["markdown"]).strip()
    title = str(cfg.get("title") or "Utopia Daily").strip()
    lines = [f"*{title}*", ""]
    for idx, a in enumerate(cfg.get("articles") or [], 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        src = str(a.get("SourceName") or a.get("source") or "").strip()
        lines.append(f"{idx}. *{at}*" + (f" · {src}" if src else ""))
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
    return "\n".join(lines).strip()


def build_text(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("text") or "").strip():
        return str(rendered["text"]).strip()
    title = str(cfg.get("title") or "Utopia Daily").strip()
    lines = [title, ""]
    for idx, a in enumerate(cfg.get("articles") or [], 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        lines.append(f"{idx}. {at}")
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
    return "\n".join(lines).strip()


def post_json(url, data):
    raw = json.dumps(data, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(url, data=raw, headers={"Content-Type": "application/json; charset=utf-8"}, method="POST")
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8", errors="replace"))


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    user_cfg = inp.get("user_config") or {}
    if task_id == "test" and cfg.get("install_check"):
        print(json.dumps({"status": "ok", "message": "runtime self-test passed"}))
        return
    if task_id == "test":
        cfg = dict(cfg)
        cfg.setdefault("title", "UtopiaDaily Telegram Test")
        cfg.setdefault("articles", [{
            "Title": "Telegram Bot Test Successful",
            "Summary": "This message verifies that your Telegram bot token and chat_id work.",
            "SourceName": "UtopiaDaily",
        }])

    base_url = str(user_cfg.get("api_base_url") or cfg.get("api_base_url") or "https://api.telegram.org").strip().rstrip("/") or "https://api.telegram.org"
    token = str(user_cfg.get("bot_token") or "").strip()
    chat_id = str(user_cfg.get("chat_id") or "").strip()
    if not token:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": f"Telegram API endpoint configured ({base_url}); bot_token and chat_id are configured per user"}))
            return
        print(json.dumps({"status": "error", "message": "telegram bot_token is empty (configure in personal push settings)"}))
        return
    if not chat_id:
        print(json.dumps({"status": "error", "message": "telegram chat_id is empty (configure in personal push settings)"}))
        return

    mode = str(user_cfg.get("parse_mode") or cfg.get("parse_mode") or "HTML").strip()
    raw_preview = user_cfg.get("disable_web_page_preview")
    if raw_preview is None:
        raw_preview = cfg.get("disable_web_page_preview")
    disable_preview = as_bool(raw_preview, True)

    if mode == "Markdown":
        body = build_markdown(cfg)
    elif mode == "plain":
        body = build_text(cfg)
    else:
        mode = "HTML"
        body = build_html(cfg)

    endpoint = f"{base_url}/bot{token}/sendMessage"
    try:
        for chunk in split_chunks(body, 3600):
            payload = {
                "chat_id": chat_id,
                "text": chunk,
                "disable_web_page_preview": disable_preview,
            }
            if mode in ("HTML", "Markdown"):
                payload["parse_mode"] = mode
            res = post_json(endpoint, payload)
            if not res.get("ok"):
                print(json.dumps({"status": "error", "message": str(res.get("description") or "telegram error")}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"telegram HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Telegram message sent"}))


if __name__ == "__main__":
    run()
