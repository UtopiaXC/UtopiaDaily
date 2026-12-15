import concurrent.futures
import datetime
import hashlib
import json
import sys
import urllib.request

UA = "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"


def get_json(url):
    req = urllib.request.Request(url, headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=15) as resp:
        return json.loads(resp.read().decode("utf-8", errors="replace"))


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    feed_type = str(cfg.get("feed_type") or "topstories").strip()
    if feed_type not in ("topstories", "beststories", "newstories"):
        feed_type = "topstories"
    try:
        min_score = int(str(cfg.get("min_score") or "30"))
    except ValueError:
        min_score = 30
    try:
        max_items = int(str(cfg.get("max_items") or "20"))
    except ValueError:
        max_items = 20

    ids = get_json(f"https://hacker-news.firebaseio.com/v0/{feed_type}.json") or []
    if task_id == "test":
        print(json.dumps({"status": "ok", "message": f"fetched {len(ids)} story IDs"}))
        return

    candidates = ids[: min(len(ids), max(max_items * 3, 40))]
    fetched = {}
    with concurrent.futures.ThreadPoolExecutor(max_workers=8) as pool:
        futs = {pool.submit(get_json, f"https://hacker-news.firebaseio.com/v0/item/{sid}.json"): sid for sid in candidates}
        for fut in concurrent.futures.as_completed(futs):
            sid = futs[fut]
            try:
                it = fut.result()
                if it and not it.get("dead") and not it.get("deleted"):
                    fetched[sid] = it
            except Exception:
                pass

    out = []
    for sid in candidates:
        it = fetched.get(sid)
        if not it:
            continue
        score = int(it.get("score") or 0)
        if score < min_score:
            continue
        title = str(it.get("title") or "").strip()
        if not title:
            continue
        ext_url = str(it.get("url") or f"https://news.ycombinator.com/item?id={sid}").strip()
        discuss = f"https://news.ycombinator.com/item?id={sid}"
        text = str(it.get("text") or "").strip()
        meta_line = f"<p>Points: {score} | Comments: {int(it.get('descendants') or 0)} | <a href=\"{discuss}\" target=\"_blank\" rel=\"noopener noreferrer\">HN Discussion</a></p>"
        body = (meta_line + "\n" + text) if text else meta_line
        summary = f"Points: {score} | Comments: {int(it.get('descendants') or 0)} | Author: {it.get('by') or ''}"
        ts = int(it.get("time") or 0)
        pub = (
            datetime.datetime.fromtimestamp(ts, tz=datetime.timezone.utc).isoformat()
            if ts > 0 else datetime.datetime.now(datetime.timezone.utc).isoformat()
        )
        out.append({
            "title": title,
            "summary": summary,
            "content": body,
            "content_type": "html",
            "render_type": "html",
            "source": "Hacker News",
            "author": str(it.get("by") or "").strip(),
            "from_url": ext_url,
            "published_at": pub,
            "fingerprint": hashlib.sha256(f"hackernews|{sid}".encode("utf-8")).hexdigest(),
        })
        if max_items > 0 and len(out) >= max_items:
            break

    print(json.dumps({"status": "ok", "data": out}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
