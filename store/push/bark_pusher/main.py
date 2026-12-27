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
        cfg.setdefault("title", "UtopiaDaily Bark Test")
        cfg.setdefault("articles", [{
            "Title": "Bark Notification Verified",
            "Summary": "Test APNs notification sent from UtopiaDaily.",
            "SourceName": "UtopiaDaily",
        }])

    server_url = str(user_cfg.get("server_url") or cfg.get("server_url") or "https://api.day.app").strip().rstrip("/") or "https://api.day.app"
    device_key = str(user_cfg.get("device_key") or "").strip()
    if not device_key:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": f"Bark server configured ({server_url}); device_key is configured per user"}))
            return
        print(json.dumps({"status": "error", "message": "bark device_key is empty (configure in personal push settings)"}))
        return

    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    body = str(rendered.get("text") or "").strip() if isinstance(rendered, dict) else ""
    if not body:
        lines = []
        for idx, a in enumerate(cfg.get("articles") or [], 1):
            at = str(a.get("Title") or a.get("title") or "").strip()
            lines.append(f"{idx}. {at}")
        body = "\n".join(lines).strip() or title

    req_body = {
        "device_key": device_key,
        "title": title,
        "body": body[:2000],
        "group": str(user_cfg.get("group") or cfg.get("group") or "UtopiaDaily").strip() or "UtopiaDaily",
        "level": str(user_cfg.get("level") or cfg.get("level") or "active").strip() or "active",
    }
    sound = str(user_cfg.get("sound") or cfg.get("sound") or "").strip()
    if sound:
        req_body["sound"] = sound
    articles = cfg.get("articles") or []
    if len(articles) == 1:
        first_url = str(articles[0].get("ExternalURL") or articles[0].get("from_url") or "").strip()
        if first_url:
            req_body["url"] = first_url

    raw = json.dumps(req_body, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(server_url + "/push", data=raw, headers={"Content-Type": "application/json; charset=utf-8"}, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            parsed = json.loads(resp.read().decode("utf-8", errors="replace"))
            if parsed.get("code", 200) != 200:
                print(json.dumps({"status": "error", "message": f"bark error {parsed.get('code')}: {parsed.get('message')}"}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"bark HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Bark notification delivered"}))


if __name__ == "__main__":
    run()
