import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.error
import urllib.request


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    if task_id == "test" and cfg.get("install_check"):
        print(json.dumps({"status": "ok", "message": "runtime self-test passed"}))
        return
    if task_id == "test":
        cfg = dict(cfg)
        cfg.setdefault("title", "UtopiaDaily Gotify Test")
        cfg.setdefault("articles", [{
            "Title": "Gotify Server Connected",
            "Summary": "Test notification from UtopiaDaily Gotify pusher.",
            "SourceName": "UtopiaDaily",
        }])

    server_url = str(cfg.get("server_url") or "").strip().rstrip("/")
    if not server_url:
        print(json.dumps({"status": "error", "message": "gotify server_url is empty"}))
        return

    token = str(cfg.get("recipient") or "").strip()
    if not token or "@" in token:
        token = str(cfg.get("app_token") or "").strip()
    if not token:
        print(json.dumps({"status": "error", "message": "gotify app_token is empty"}))
        return

    try:
        priority = int(str(cfg.get("priority") or "5").strip())
    except ValueError:
        priority = 5
    priority = max(0, min(10, priority))

    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    md = str(rendered.get("markdown") or "").strip() if isinstance(rendered, dict) else ""
    if not md:
        lines = []
        for idx, a in enumerate(cfg.get("articles") or [], 1):
            at = str(a.get("Title") or a.get("title") or "").strip()
            url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
            lines.append(f"{idx}. [{at}]({url})" if url else f"{idx}. {at}")
        md = "\n".join(lines).strip() or title

    payload = {
        "title": title,
        "message": md,
        "priority": priority,
        "extras": {"client::display": {"contentType": "text/markdown"}},
    }
    raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(
        server_url + "/message",
        data=raw,
        headers={"Content-Type": "application/json; charset=utf-8", "X-Gotify-Key": token},
        method="POST",
    )
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            if resp.status < 200 or resp.status >= 300:
                print(json.dumps({"status": "error", "message": f"gotify HTTP {resp.status}"}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"gotify HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Gotify message delivered"}))


if __name__ == "__main__":
    run()
