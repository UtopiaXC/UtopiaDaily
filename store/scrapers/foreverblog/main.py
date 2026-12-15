import datetime
import email.utils
import hashlib
import html
import html.parser
import json
import re
import sys
import urllib.request
import xml.etree.ElementTree as ET

DEFAULT_URL = "https://www.foreverblog.cn/feeds.html"
UA = "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"
SPACE_RE = re.compile(r"\s+")
TAG_RE = re.compile(r"<[^>]+>")


def parse_date(raw):
    s = (raw or "").strip()
    if not s:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()
    for fmt in ("%Y-%m-%d %H:%M:%S", "%Y-%m-%d %H:%M", "%Y-%m-%d"):
        try:
            dt = datetime.datetime.strptime(s, fmt).replace(tzinfo=datetime.timezone.utc)
            return dt.isoformat()
        except Exception:
            pass
    try:
        dt = email.utils.parsedate_to_datetime(s)
        if dt.tzinfo is None:
            dt = dt.replace(tzinfo=datetime.timezone.utc)
        return dt.astimezone(datetime.timezone.utc).isoformat()
    except Exception:
        return datetime.datetime.now(datetime.timezone.utc).isoformat()


class ForeverBlogParser(html.parser.HTMLParser):
    def __init__(self):
        super().__init__()
        self.rows = []
        self.cur = None
        self.stack = []
        self.capture = None
        self.buf = []

    def _has_class(self, attrs_dict, cls):
        return cls in (attrs_dict.get("class") or "").split()

    def handle_starttag(self, tag, attrs):
        ad = dict(attrs)
        cls_list = (ad.get("class") or "").split()
        if self.cur is None and "feed-row" in cls_list:
            self.cur = {
                "feed_id": (ad.get("data-feed-id") or "").strip(),
                "category": (ad.get("data-category") or "").strip(),
                "title": "",
                "url": "",
                "summary": "",
                "author": "",
                "topics": [],
                "time": "",
                "img": "",
            }
            self.stack = [tag]
            return
        if self.cur is None:
            return
        self.stack.append(tag)
        if "feed-row__article" in cls_list:
            self.in_article = True
        if tag == "a" and getattr(self, "in_article", False) and not self.cur["url"] and not getattr(self, "in_blog", False):
            self.cur["url"] = (ad.get("href") or "").strip()
            self.capture = "title"
            self.buf = []
        elif tag == "p" and getattr(self, "in_article", False) and not self.cur["summary"]:
            self.capture = "summary"
            self.buf = []
        elif "feed-row__blog" in cls_list:
            self.in_blog = True
        elif tag == "a" and getattr(self, "in_blog", False):
            self.capture = "author"
            self.buf = []
        elif "topic-label" in cls_list:
            self.capture = "topic"
            self.buf = []
        elif tag == "time":
            self.capture = "time"
            self.buf = []
        elif tag == "img" and not self.cur["img"]:
            src = (ad.get("src") or "").strip()
            if src.startswith(("http://", "https://")):
                self.cur["img"] = src

    def handle_data(self, data):
        if self.cur is not None and self.capture:
            self.buf.append(data)

    def handle_endtag(self, tag):
        if self.cur is None:
            return
        if self.capture and ((self.capture == "title" and tag == "a") or (self.capture == "summary" and tag == "p") or (self.capture == "author" and tag == "a") or (self.capture == "topic" and tag == "span") or (self.capture == "time" and tag == "time")):
            txt = SPACE_RE.sub(" ", "".join(self.buf)).strip()
            if self.capture == "title":
                self.cur["title"] = txt
            elif self.capture == "summary":
                self.cur["summary"] = txt
            elif self.capture == "author":
                self.cur["author"] = txt
            elif self.capture == "topic" and txt and txt not in self.cur["topics"]:
                self.cur["topics"].append(txt)
            elif self.capture == "time":
                self.cur["time"] = txt
            self.capture = None
            self.buf = []
        if tag == "div" and getattr(self, "in_blog", False):
            self.in_blog = False
        if self.stack:
            self.stack.pop()
        if not self.stack:
            self.in_article = False
            self.in_blog = False
            self.rows.append(self.cur)
            self.cur = None


def parse_foreverblog_html(text, max_items):
    parser = ForeverBlogParser()
    parser.feed(text)
    out = []
    for row in parser.rows:
        title = row["title"] or row["url"]
        if not title:
            continue
        topics = []
        if row["category"]:
            topics.append(row["category"])
        for t in row["topics"]:
            if t not in topics:
                topics.append(t)
        parts = []
        if row["summary"]:
            parts.append(row["summary"])
        if row["author"]:
            parts.append("博客: " + row["author"])
        if topics:
            parts.append("分类: " + " / ".join(topics))
        fp_key = row["feed_id"] or row["url"] or title
        item = {
            "title": title,
            "summary": row["summary"][:220],
            "content": "\n\n".join(parts) or title,
            "content_type": "markdown",
            "render_type": "raw",
            "source": "十年之约",
            "author": row["author"],
            "from_url": row["url"],
            "published_at": parse_date(row["time"]),
            "fingerprint": hashlib.sha256(f"foreverblog|{fp_key}".encode("utf-8")).hexdigest(),
        }
        if row["img"]:
            item["media"] = [{"type": "image", "url": row["img"]}]
        out.append(item)
        if max_items > 0 and len(out) >= max_items:
            break
    return out


def parse_xml_fallback(raw_bytes, max_items):
    root = ET.fromstring(raw_bytes)
    channel = next((c for c in root if c.tag.lower().endswith("channel")), root)
    out = []
    for it in channel:
        if not it.tag.lower().endswith(("item", "entry")):
            continue
        title = ""
        link = ""
        desc = ""
        pub = ""
        for ch in it:
            ln = ch.tag.split("}", 1)[-1].lower()
            if ln == "title":
                title = SPACE_RE.sub(" ", html.unescape(TAG_RE.sub(" ", ch.text or ""))).strip()
            elif ln == "link":
                link = (ch.attrib.get("href") or ch.text or "").strip()
            elif ln in ("description", "summary", "content"):
                desc = SPACE_RE.sub(" ", html.unescape(TAG_RE.sub(" ", ch.text or ""))).strip()
            elif ln in ("pubdate", "published", "updated"):
                pub = (ch.text or "").strip()
        if not title and not link:
            continue
        out.append({
            "title": title or link,
            "summary": desc[:220],
            "content": desc or title,
            "content_type": "markdown",
            "render_type": "raw",
            "source": "十年之约",
            "from_url": link,
            "published_at": parse_date(pub),
            "fingerprint": hashlib.sha256(f"foreverblog|{link or title}".encode("utf-8")).hexdigest(),
        })
        if max_items > 0 and len(out) >= max_items:
            break
    return out


def scrape(url, max_items):
    u = (url or "").strip()
    if not u or u == "https://www.foreverblog.cn/feeds.xml":
        u = DEFAULT_URL
    req = urllib.request.Request(u, headers={"User-Agent": UA})
    with urllib.request.urlopen(req, timeout=25) as resp:
        raw = resp.read(6 * 1024 * 1024)
    text = raw.decode("utf-8", errors="replace").lstrip()
    if text.startswith("<") and ("<rss" in text[:400].lower() or "<feed" in text[:400].lower() or text[:120].lower().startswith("<?xml")):
        return parse_xml_fallback(raw, max_items)
    return parse_foreverblog_html(text, max_items)


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    try:
        max_items = int(str(cfg.get("max_items") or "20"))
    except ValueError:
        max_items = 20
    data = scrape(cfg.get("feed_url"), 5 if task_id == "test" else max_items)
    if task_id == "test":
        print(json.dumps({"status": "ok", "message": f"fetched {len(data)} foreverblog posts"}))
    else:
        print(json.dumps({"status": "ok", "data": data}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
