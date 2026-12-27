import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.error
import urllib.request


def build_text(cfg):
    rendered = cfg.get("rendered") or {}
    if isinstance(rendered, dict) and str(rendered.get("text") or "").strip():
        return str(rendered["text"]).strip()
    title = str(cfg.get("title") or "Utopia Daily").strip()
    lines = [title, ""]
    for idx, a in enumerate(cfg.get("articles") or [], 1):
        at = str(a.get("Title") or a.get("title") or "").strip()
        src = str(a.get("SourceName") or a.get("source") or "").strip()
        lines.append(f"{idx}. {at}" + (f" [{src}]" if src else ""))
        summary = str(a.get("Summary") or a.get("summary") or "").strip()
        if summary:
            lines.append(summary[:180])
        url = str(a.get("ExternalURL") or a.get("from_url") or "").strip()
        if url:
            lines.append(url)
        lines.append("")
    return "\n".join(lines).strip()


def resolve_target(user_cfg):
    t_type = str(user_cfg.get("target_type") or "private").strip().lower() or "private"
    raw = str(user_cfg.get("target_id") or "").strip()
    if raw.startswith("group:"):
        t_type = "group"
        raw = raw[len("group:"):].strip()
    elif raw.startswith("private:"):
        t_type = "private"
        raw = raw[len("private:"):].strip()
    if not raw:
        raise ValueError("qq target_id is empty (configure in personal push settings)")
    return t_type, int(raw)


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
        cfg.setdefault("title", "UtopiaDaily QQ Bot Test")
        cfg.setdefault("articles", [{
            "Title": "OneBot v11 Connection Verified",
            "Summary": "Test digest sent via UtopiaDaily QQ OneBot module.",
            "SourceName": "UtopiaDaily",
        }])

    user_api_url = str(user_cfg.get("api_url") or "").strip().rstrip("/")
    mod_api_url = str(cfg.get("api_url") or "").strip().rstrip("/")
    base_url = user_api_url or mod_api_url
    raw_target = str(user_cfg.get("target_id") or "").strip()
    if not raw_target:
        if task_id == "test":
            msg = f"OneBot endpoint configured ({base_url}); target_id is configured per user" if base_url else "OneBot module ready; configure api_url and target_id in personal push settings"
            print(json.dumps({"status": "ok", "message": msg}))
            return
        print(json.dumps({"status": "error", "message": "qq target_id is empty (configure in personal push settings)"}))
        return
    if not base_url:
        print(json.dumps({"status": "error", "message": "onebot api_url is empty"}))
        return

    try:
        t_type, target_id = resolve_target(user_cfg)
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    text = build_text(cfg)
    if t_type == "group":
        endpoint = base_url + "/send_group_msg"
        payload = {"group_id": target_id, "message": text}
    else:
        endpoint = base_url + "/send_private_msg"
        payload = {"user_id": target_id, "message": text}

    headers = {"Content-Type": "application/json; charset=utf-8"}
    if user_api_url:
        token = str(user_cfg.get("access_token") or "").strip()
    else:
        token = str(user_cfg.get("access_token") or cfg.get("access_token") or "").strip()
    if token:
        headers["Authorization"] = "Bearer " + token

    raw = json.dumps(payload, ensure_ascii=False).encode("utf-8")
    req = urllib.request.Request(endpoint, data=raw, headers=headers, method="POST")
    try:
        with urllib.request.urlopen(req, timeout=20) as resp:
            body = json.loads(resp.read().decode("utf-8", errors="replace"))
            status = str(body.get("status") or "").lower()
            if status and status != "ok":
                print(json.dumps({"status": "error", "message": f"onebot error retcode={body.get('retcode')}: {body.get('msg') or body.get('wording')}"}))
                return
    except urllib.error.HTTPError as e:
        detail = e.read().decode("utf-8", errors="replace")[:300]
        print(json.dumps({"status": "error", "message": f"onebot HTTP {e.code}: {detail}"}))
        return
    except Exception as e:
        print(json.dumps({"status": "error", "message": str(e)}))
        return

    print(json.dumps({"status": "ok", "message": "QQ message delivered"}))


if __name__ == "__main__":
    run()
