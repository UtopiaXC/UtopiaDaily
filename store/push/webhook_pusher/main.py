import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.error
import urllib.request


def resolve_title(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("subject") or "").strip():
        return str(rendered["subject"]).strip()
    return str(cfg.get("title") or "Utopia Daily").strip() or "Utopia Daily"


def build_markdown(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("markdown") or "").strip():
        return str(rendered["markdown"]).strip()
    title = resolve_title(cfg)
    articles = cfg.get("articles") or []
    lines = ["### " + title, ""]
    for idx, a in enumerate(articles, 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        src = str(a.get("SourceName") or a.get("source") or "").strip()
        head = f"{idx}. **{at}**" + (f" · {src}" if src else "")
        lines.append(head)
        summary = str(a.get("Summary") or a.get("summary") or "").strip()
        if summary:
            lines.append("> " + summary)
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
        lines.append("")
    return "\n".join(lines).strip()


def build_text(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("text") or "").strip():
        return str(rendered["text"]).strip()
    title = resolve_title(cfg)
    articles = cfg.get("articles") or []
    lines = [title, ""]
    for idx, a in enumerate(articles, 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        src = str(a.get("SourceName") or a.get("source") or "").strip()
        lines.append(f"{idx}. {at}" + (f" [{src}]" if src else ""))
        summary = str(a.get("Summary") or a.get("summary") or "").strip()
        if summary:
            lines.append(summary)
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
        lines.append("")
    return "\n".join(lines).strip()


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
        cfg.setdefault("title", "UtopiaDaily Webhook Test")
        cfg.setdefault("articles", [{
            "Title": "Webhook Connectivity Verified",
            "Summary": "This test message confirms your UtopiaDaily webhook endpoint works properly.",
            "SourceName": "UtopiaDaily",
        }])

    target_url = str(user_cfg.get("webhook_url") or "").strip()
    if not target_url:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": "Webhook module ready; configure webhook_url in personal push settings"}))
            return
        print(json.dumps({"status": "error", "message": "webhook url is empty (configure in personal push settings)"}))
        return

    fmt = str(user_cfg.get("payload_format") or "utopia_json").strip()
    headers = {"Content-Type": "application/json; charset=utf-8", "User-Agent": "UtopiaDaily-Push/0.0.2"}
    auth_name = str(user_cfg.get("auth_header_name") or "").strip()
    auth_val = str(user_cfg.get("auth_header_value") or "").strip()
    if auth_name and auth_val:
        headers[auth_name] = auth_val

    if fmt == "text_plain":
        headers["Content-Type"] = "text/plain; charset=utf-8"
        body = build_text(cfg).encode("utf-8")
    elif fmt == "slack_compatible":
        body = json.dumps({"text": f"*{resolve_title(cfg)}*\n\n{build_markdown(cfg)}"}, ensure_ascii=False).encode("utf-8")
    else:
        body = json.dumps({
            "title": resolve_title(cfg),
            "recipient": target_url,
            "theme_id": cfg.get("theme_id", ""),
            "count": len(cfg.get("articles") or []),
            "markdown": build_markdown(cfg),
            "text": build_text(cfg),
            "articles": cfg.get("articles") or [],
        }, ensure_ascii=False).encode("utf-8")

    req = urllib.request.Request(target_url, data=body, headers=headers, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            if resp.status < 200 or resp.status >= 300:
                print(json.dumps({"status": "error", "message": f"webhook returned HTTP {resp.status}"}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"webhook HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Webhook delivered"}))


if __name__ == "__main__":
    run()
