import datetime
import hashlib
import html
import json
import re
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.request
import xml.etree.ElementTree as ET

TAG_RE = re.compile(r"<[^>]+>")
SPACE_RE = re.compile(r"\s+")
IMG_RE = re.compile(r'<img[^>]+src=["\']([^"\']+)["\']', re.I)
FEED_URL = "https://www.ruanyifeng.com/blog/atom.xml"
UA = "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"


def strip_html(raw):
    return SPACE_RE.sub(" ", html.unescape(TAG_RE.sub(" ", raw or ""))).strip()


def parse_date(raw):
    s = (raw or "").strip()
    if not s:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()
    try:
        dt = datetime.datetime.fromisoformat(s.replace("Z", "+00:00"))
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=datetime.timezone.utc)
        return dt.astimezone(datetime.timezone.utc).isoformat()
    except Exception:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()


def lname(tag):
    return tag.split("}", 1)[-1].lower() if "}" in tag else tag.lower()


def ctext(elem, *names):
    want = {n.lower() for n in names}
    for ch in elem:
        if lname(ch.tag) in want and (ch.text or "").strip():
            return ch.text.strip()
    return ""


def scrape(only_weekly, max_items):
    req = urllib.request.Request(FEED_URL, headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=25) as resp:
        raw = resp.read(8 * 1024 * 1024)
    root = ET.fromstring(raw)
    items = []
    for entry in root:
        if lname(entry.tag) != "entry":
            continue
        title = strip_html(ctext(entry, "title"))
        if only_weekly and ("周刊" not in title and "weekly" not in title.lower()):
            continue
        link = ""
        for ch in entry:
            if lname(ch.tag) == "link" and (ch.attrib.get("href") or "").strip():
                link = ch.attrib["href"].strip()
                break
        content = ctext(entry, "content", "summary")
        summary = strip_html(ctext(entry, "summary") or content)[:240]
        pub = parse_date(ctext(entry, "published", "updated"))
        guid = ctext(entry, "id") or link or title
        fp = hashlib.sha256(f"ruanyifeng_weekly|{guid}".encode("utf-8")).hexdigest()
        media = [{"type": "image", "url": u} for u in IMG_RE.findall(content or "")[:3] if u.startswith(("http://", "https://"))]
        items.append({
            "title": title or "阮一峰的网络日志",
            "summary": summary,
            "content": content or summary,
            "content_type": "html" if "<" in (content or "") else "markdown",
            "render_type": "html" if "<" in (content or "") else "raw",
            "source": "阮一峰的网络日志",
            "author": "阮一峰",
            "from_url": link,
            "published_at": pub,
            "fingerprint": fp,
            "media": media,
        })
        if max_items > 0 and len(items) >= max_items:
            break
    return items


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    only_w = cfg.get("only_weekly")
    if not isinstance(only_w, bool):
        only_w = str(only_w or "").strip().lower() in ("true", "1", "yes")
    try:
        max_items = int(str(cfg.get("max_items") or "15"))
    except ValueError:
        max_items = 15
    data = scrape(only_w, 5 if task_id == "test" else max_items)
    if task_id == "test":
        print(json.dumps({"status": "ok", "message": f"fetched {len(data)} feed items"}))
    else:
        print(json.dumps({"status": "ok", "data": data}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
