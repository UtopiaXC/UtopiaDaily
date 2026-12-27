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
import urllib.parse
import urllib.request


def resolve_title_and_md(cfg):
    rendered = cfg.get("rendered") or {}
    title = str((rendered.get("subject") if isinstance(rendered, dict) else "") or cfg.get("title") or "Utopia Daily").strip()
    if isinstance(rendered, dict) and str(rendered.get("markdown") or "").strip():
        return title, str(rendered["markdown"]).strip()
    lines = [f"### {title}", ""]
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
    return title, "\n".join(lines).strip()


def sign_url(base_url, secret):
    if not secret:
        return base_url
    ts = int(time.time() * 1000)
    to_sign = f"{ts}\n{secret}".encode("utf-8")
    sign = base64.b64encode(hmac.new(secret.encode("utf-8"), to_sign, hashlib.sha256).digest()).decode("ascii")
    sep = "&" if "?" in base_url else "?"
    return f"{base_url}{sep}timestamp={ts}&sign={urllib.parse.quote(sign, safe='')}"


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
        cfg.setdefault("title", "UtopiaDaily DingTalk Test")
        cfg.setdefault("articles", [{
            "Title": "DingTalk Bot Connected",
            "Summary": "Test Markdown digest from UtopiaDaily.",
            "SourceName": "UtopiaDaily",
        }])

    target_url = str(user_cfg.get("webhook_url") or "").strip()
    if not target_url:
        if task_id == "test":
            print(json.dumps({"status": "ok", "message": "DingTalk module ready; configure webhook_url in personal push settings"}))
            return
        print(json.dumps({"status": "error", "message": "dingtalk webhook_url is empty (configure in personal push settings)"}))
        return

    signed_url = sign_url(target_url, str(user_cfg.get("sign_secret") or "").strip())
    title, md = resolve_title_and_md(cfg)
    raw = json.dumps({"msgtype": "markdown", "markdown": {"title": title, "text": md}}, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(signed_url, data=raw, headers={"Content-Type": "application/json; charset=utf-8"}, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            body = json.loads(resp.read().decode("utf-8", errors="replace"))
            if body.get("errcode", 0) != 0:
                print(json.dumps({"status": "error", "message": f"dingtalk error {body.get('errcode')}: {body.get('errmsg')}"}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"dingtalk HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "DingTalk digest delivered"}))


if __name__ == "__main__":
    run()
