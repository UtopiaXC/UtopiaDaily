import datetime
import email.utils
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
import urllib.parse
import urllib.request
import xml.etree.ElementTree as ET

TAG_RE = re.compile(r"<[^>]+>")
SPACE_RE = re.compile(r"\s+")
IMG_RE = re.compile(r'<img[^>]+src=["\']([^"\']+)["\']', re.I)


def strip_html(raw):
    if not raw:
        return ""
    return SPACE_RE.sub(" ", html.unescape(TAG_RE.sub(" ", raw))).strip()


def parse_date(raw):
    s = (raw or "").strip()
    if not s:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()
    try:
        dt = email.utils.parsedate_to_datetime(s)
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=datetime.timezone.utc)
        return dt.astimezone(datetime.timezone.utc).isoformat()
    except Exception:
        pass
    try:
        iso = s.replace("Z", "+00:00")
        dt = datetime.datetime.fromisoformat(iso)
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=datetime.timezone.utc)
        return dt.astimezone(datetime.timezone.utc).isoformat()
    except Exception:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()


def local_name(tag):
    return tag.split("}", 1)[-1].lower() if "}" in tag else tag.lower()


def child_text(elem, *names):
    want = {n.lower() for n in names}
    for ch in elem:
        if local_name(ch.tag) in want and (ch.text or "").strip():
            return ch.text.strip()
    return ""


def parse_feed(xml_bytes, module_id, source_fallback, max_items):
    root = ET.fromstring(xml_bytes)
    rname = local_name(root.tag)
    items = []

    if rname == "feed":
        src = child_text(root, "title") or source_fallback
        for entry in root:
            if local_name(entry.tag) != "entry":
                continue
            title = strip_html(child_text(entry, "title"))
            link = ""
            for ch in entry:
                if local_name(ch.tag) == "link":
                    rel = (ch.attrib.get("rel") or "alternate").lower()
                    href = (ch.attrib.get("href") or "").strip()
                    if rel == "alternate" and href:
                        link = href
                        break
                    if not link and href:
                        link = href
            content = child_text(entry, "content", "summary")
            summary = strip_html(child_text(entry, "summary") or content)[:240]
            author = ""
            for ch in entry:
                if local_name(ch.tag) == "author":
                    author = child_text(ch, "name") or (ch.text or "").strip()
                    if author:
                        break
            pub = parse_date(child_text(entry, "published", "updated"))
            guid = child_text(entry, "id") or link or title
            fp = hashlib.sha256(f"{module_id}|{guid}".encode("utf-8")).hexdigest()
            media = [{"type": "image", "url": u} for u in IMG_RE.findall(content or "")[:3] if u.startswith(("http://", "https://"))]
            items.append({
                "title": title or link or src,
                "summary": summary,
                "content": content or summary,
                "content_type": "html" if "<" in (content or "") else "markdown",
                "render_type": "html" if "<" in (content or "") else "raw",
                "source": src,
                "author": author,
                "from_url": link,
                "published_at": pub,
                "fingerprint": fp,
                "media": media,
            })
            if max_items > 0 and len(items) >= max_items:
                break
        return items

    channel = None
    for ch in root:
        if local_name(ch.tag) == "channel":
            channel = ch
            break
    src = child_text(channel if channel is not None else root, "title") or source_fallback
    container = channel if channel is not None else root
    entries = [ch for ch in container if local_name(ch.tag) == "item"]
    if not entries:
        entries = [ch for ch in root if local_name(ch.tag) == "item"]

    for it in entries:
        title = strip_html(child_text(it, "title"))
        link = child_text(it, "link")
        content = child_text(it, "encoded", "content", "description")
        summary = strip_html(child_text(it, "description") or content)[:240]
        author = child_text(it, "creator", "author")
        pub = parse_date(child_text(it, "pubdate", "date", "updated"))
        guid = child_text(it, "guid") or link or title
        fp = hashlib.sha256(f"{module_id}|{guid}".encode("utf-8")).hexdigest()
        media = []
        for ch in it:
            if local_name(ch.tag) in ("enclosure", "content") and (ch.attrib.get("url") or "").startswith(("http://", "https://")):
                media.append({"type": "image", "url": ch.attrib["url"]})
        for u in IMG_RE.findall(content or "")[:3]:
            if u.startswith(("http://", "https://")):
                media.append({"type": "image", "url": u})
        items.append({
            "title": title or link or src,
            "summary": summary,
            "content": content or summary,
            "content_type": "html" if "<" in (content or "") else "markdown",
            "render_type": "html" if "<" in (content or "") else "raw",
            "source": src,
            "author": author,
            "from_url": link,
            "published_at": pub,
            "fingerprint": fp,
            "media": media[:4],
        })
        if max_items > 0 and len(items) >= max_items:
            break
    return items


def fetch_url(url, ua):
    req = urllib.request.Request(url, headers={"User-Agent": ua, "Accept": "application/rss+xml, application/atom+xml, application/xml, text/xml, */*"})
    with urllib.request.urlopen(req, timeout=25) as resp:
        return resp.read(8 * 1024 * 1024)


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    raw_urls = cfg.get("feed_urls") or []
    if isinstance(raw_urls, str):
        urls = [u.strip() for u in raw_urls.splitlines() if u.strip()]
    else:
        urls = [str(u).strip() for u in raw_urls if str(u).strip()]
    ua = str(cfg.get("user_agent") or "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)").strip()
    try:
        max_items = int(str(cfg.get("max_items_per_feed") or "15"))
    except ValueError:
        max_items = 15

    if not urls:
        if task_id == "test" and cfg.get("install_check"):
            print(json.dumps({"status": "ok", "message": "RSS parser runtime ready"}))
            return
        msg = "no feed_urls configured"
        print(json.dumps({"status": "error" if task_id == "test" else "ok", "data": [], "message": msg}))
        return

    if task_id == "test":
        raw = fetch_url(urls[0], ua)
        parsed = parse_feed(raw, "rss_feed", urllib.parse.urlparse(urls[0]).netloc or "RSS", 5)
        print(json.dumps({"status": "ok", "message": f"fetched {len(parsed)} feed items"}))
        return

    out = []
    errors = []
    for u in urls:
        try:
            host = urllib.parse.urlparse(u).netloc or "RSS"
            out.extend(parse_feed(fetch_url(u, ua), "rss_feed", host, max_items))
        except Exception as e:
            errors.append(f"{u}: {e}")
    if not out and errors:
        print(json.dumps({"status": "error", "message": "; ".join(errors)}))
        return
    print(json.dumps({"status": "ok", "data": out}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
