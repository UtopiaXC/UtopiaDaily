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
    user_cfg = inp.get("user_config") or {}
    if task_id == "test" and cfg.get("install_check"):
        print(json.dumps({"status": "ok", "message": "runtime self-test passed"}))
        return
    if task_id == "test":
        cfg = dict(cfg)
        cfg.setdefault("title", "UtopiaDaily Discord Test")
        cfg.setdefault("articles", [{
            "Title": "Discord Webhook Connected",
            "Summary": "Test digest delivered by UtopiaDaily Discord pusher.",
            "SourceName": "UtopiaDaily",
        }])

    target_url = str(user_cfg.get("webhook_url") or "").strip()
    if not target_url:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": "Discord module ready; configure webhook_url in personal push settings"}))
            return
        print(json.dumps({"status": "error", "message": "discord webhook_url is empty (configure in personal push settings)"}))
        return

    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    username = str(user_cfg.get("username") or cfg.get("username") or "Utopia Daily").strip() or "Utopia Daily"
    md = str(rendered.get("markdown") or "").strip() if isinstance(rendered, dict) else ""
    if not md:
        lines = [f"**{title}**", ""]
        for idx, a in enumerate(cfg.get("articles") or [], 1):
            at = str(a.get("Title") or a.get("title") or "").strip()
            url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
            lines.append(f"{idx}. [{at}]({url})" if url else f"{idx}. {at}")
        md = "\n".join(lines).strip()

    chunks = [md[i:i + 1850] for i in range(0, max(1, len(md)), 1850)]
    try:
        for chunk in chunks:
            raw = json.dumps({"username": username, "content": chunk}, ensure_ascii=False).encode("utf-8")
            req = urllib.request.Request(target_url, data=raw, headers={"Content-Type": "application/json; charset=utf-8"}, method="POST")
            with urllib.request.urlopen(req, timeout=20) as resp:
                if resp.status < 200 or resp.status >= 300:
                    print(json.dumps({"status": "error", "message": f"discord HTTP {resp.status}"}))
                    return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"discord HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Discord digest delivered"}))


if __name__ == "__main__":
    run()
