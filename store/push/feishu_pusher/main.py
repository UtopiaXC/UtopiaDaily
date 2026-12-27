import base64
import hashlib
import hmac
import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import time
import urllib.error
import urllib.request


def resolve_title_and_md(cfg):
    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    if isinstance(rendered, dict) and str(rendered.get("markdown") or "").strip():
        return title, str(rendered["markdown"]).strip()
    lines = []
    for idx, a in enumerate(cfg.get("articles") or [], 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        src = str(a.get("SourceName") or a.get("source") or "").strip()
        lines.append(f"{idx}. **{at}**" + (f" · {src}" if src else ""))
        summary = str(a.get("Summary") or a.get("summary") or "").strip()
        if summary:
            lines.append("> " + summary[:220])
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
        lines.append("")
    return title, "\n".join(lines).strip() or "No articles."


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
        cfg.setdefault("title", "UtopiaDaily Feishu Test")
        cfg.setdefault("articles", [{
            "Title": "Feishu Bot Connected",
            "Summary": "Test interactive digest card from UtopiaDaily.",
            "SourceName": "UtopiaDaily",
        }])

    target_url = str(user_cfg.get("webhook_url") or "").strip()
    if not target_url:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": "Feishu module ready; configure webhook_url in personal push settings"}))
            return
        print(json.dumps({"status": "error", "message": "feishu webhook_url is empty (configure in personal push settings)"}))
        return

    title, md = resolve_title_and_md(cfg)
    payload = {
        "msg_type": "interactive",
        "card": {
            "header": {
                "title": {"tag": "plain_text", "content": title},
                "template": "blue",
            },
            "elements": [{"tag": "markdown", "content": md}],
        },
    }
    secret = str(user_cfg.get("sign_secret") or "").strip()
    if secret:
        ts = int(time.time())
        key = f"{ts}\n{secret}".encode("utf-8")
        sign = base64.b64encode(hmac.new(key, b"", hashlib.sha256).digest()).decode("ascii")
        payload["timestamp"] = str(ts)
        payload["sign"] = sign

    raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(target_url, data=raw, headers={"Content-Type": "application/json; charset=utf-8"}, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            body = json.loads(resp.read().decode("utf-8", errors="replace"))
            code = body.get("code", body.get("StatusCode", 0))
            if code != 0:
                print(json.dumps({"status": "error", "message": str(body.get("msg") or body.get("StatusMessage") or f"feishu error {code}")}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"feishu HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "Feishu card delivered"}))


if __name__ == "__main__":
    run()
