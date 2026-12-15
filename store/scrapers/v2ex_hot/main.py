import datetime
import hashlib
import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.request

UA = "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"


def fetch_topics(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8", errors="replace"))


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    mode = str(cfg.get("mode") or "hot").strip().lower()
    try:
        max_items = int(str(cfg.get("max_items") or "20"))
    except ValueError:
        max_items = 20

    if task_id == "test":
        topics = fetch_topics("https://www.v2ex.com/api/topics/hot.json")
        print(json.dumps({"status": "ok", "message": f"fetched {len(topics)} topics"}))
        return

    endpoints = []
    if mode in ("hot", "both"):
        endpoints.append("https://www.v2ex.com/api/topics/hot.json")
    if mode in ("latest", "both"):
        endpoints.append("https://www.v2ex.com/api/topics/latest.json")
    if not endpoints:
        endpoints = ["https://www.v2ex.com/api/topics/hot.json"]

    seen = set()
    out = []
    for ep in endpoints:
        for tp in fetch_topics(ep):
            tid = tp.get("id")
            if tid in seen:
                continue
            seen.add(tid)
            title = str(tp.get("title") or "").strip()
            ext_url = str(tp.get("url") or f"https://www.v2ex.com/t/{tid}").strip()
            content = str(tp.get("content") or title).strip()
            member = tp.get("member") or {}
            author = str(member.get("username") or "").strip()
            node = tp.get("node") or {}
            node_title = str(node.get("title") or node.get("name") or "").strip()
            created = tp.get("created") or 0
            pub = (
                datetime.datetime.fromtimestamp(int(created), tz=datetime.timezone.utc).isoformat()
                if created else datetime.datetime.now(datetime.timezone.utc).isoformat()
            )
            summary = f"[{node_title}] {content[:200]}" if node_title else content[:220]
            out.append({
                "title": title,
                "summary": summary[:240],
                "content": content,
                "content_type": "markdown",
                "render_type": "raw",
                "source": "V2EX",
                "author": author,
                "from_url": ext_url,
                "published_at": pub,
                "fingerprint": hashlib.sha256(f"v2ex|{tid}".encode("utf-8")).hexdigest(),
            })
            if max_items > 0 and len(out) >= max_items:
                break
        if max_items > 0 and len(out) >= max_items:
            break

    print(json.dumps({"status": "ok", "data": out}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
