import datetime
import hashlib
import html
import html.parser
import json
import re
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.request

UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0.0.0 Safari/537.36"
BG_IMG_RE = re.compile(r"background-image:\s*url\(['\"]?(https?://[^)'\"]+)['\"]?\)", re.I)
SPACE_RE = re.compile(r"\s+")


def extract_handle(raw):
    s = str(raw or "").strip()
    for p in ("https://t.me/s/", "http://t.me/s/", "https://t.me/", "http://t.me/"):
        if s.startswith(p):
            s = s[len(p):]
    s = s.lstrip("@").strip("/")
    return s.split("/")[0] if s else ""


class TgWebParser(html.parser.HTMLParser):
    def __init__(self):
        super().__init__()
        self.channel_title = ""
        self.messages = []
        self._in_title = False
        self._cur = None
        self._depth = 0
        self._in_text = False
        self._text_depth = 0
        self._in_reply = False
        self._reply_depth = 0
        self._in_reply_author = False
        self._link_href = ""

    def handle_starttag(self, tag, attrs):
        ad = dict(attrs)
        cls = set((ad.get("class") or "").split())
        if "tgme_channel_info_header_title" in cls:
            self._in_title = True
        if self._cur is None and "tgme_widget_message" in cls and ad.get("data-post"):
            self._cur = {
                "data_post": ad.get("data-post"),
                "datetime": "",
                "text_parts": [],
                "media": [],
                "reply_author": "",
                "reply_text": [],
                "reply_href": "",
            }
            self._depth = 1
            return
        if self._cur is None:
            return
        self._depth += 1

        if tag == "time" and not self._cur["datetime"] and ad.get("datetime"):
            self._cur["datetime"] = ad["datetime"]
        if "tgme_widget_message_photo_wrap" in cls:
            m = BG_IMG_RE.search(ad.get("style") or "")
            if m:
                self._cur["media"].append({"type": "image", "url": m.group(1)})
        if "tgme_widget_message_reply" in cls:
            self._in_reply = True
            self._reply_depth = 1
            href = (ad.get("href") or "").strip()
            if href and not href.startswith("http"):
                href = "https://t.me" + href
            self._cur["reply_href"] = href
            return
        if self._in_reply:
            self._reply_depth += 1
            if "tgme_widget_message_author_name" in cls:
                self._in_reply_author = True
            return

        if "tgme_widget_message_text" in cls and not self._in_text:
            self._in_text = True
            self._text_depth = 1
            return
        if self._in_text:
            self._text_depth += 1
            if tag == "br":
                self._cur["text_parts"].append("\n")
            elif tag == "a":
                self._link_href = (ad.get("href") or "").strip()
                if self._link_href:
                    self._cur["text_parts"].append("[")
            elif tag in ("b", "strong"):
                self._cur["text_parts"].append("**")
            elif tag == "code":
                self._cur["text_parts"].append("`")

    def handle_data(self, data):
        if self._in_title:
            self.channel_title += data
        if self._cur is None:
            return
        if self._in_reply_author:
            self._cur["reply_author"] += data
        elif self._in_reply:
            self._cur["reply_text"].append(data)
        elif self._in_text:
            self._cur["text_parts"].append(data)

    def handle_endtag(self, tag):
        if self._in_title and tag in ("div", "span"):
            self.channel_title = SPACE_RE.sub(" ", self.channel_title).strip()
            self._in_title = False
        if self._cur is None:
            return
        if self._in_reply:
            self._in_reply_author = False
            self._reply_depth -= 1
            if self._reply_depth <= 0:
                self._in_reply = False
        elif self._in_text:
            if tag == "a" and self._link_href:
                self._cur["text_parts"].append(f"]({self._link_href})")
                self._link_href = ""
            elif tag in ("b", "strong"):
                self._cur["text_parts"].append("**")
            elif tag == "code":
                self._cur["text_parts"].append("`")
            self._text_depth -= 1
            if self._text_depth <= 0:
                self._in_text = False
        self._depth -= 1
        if self._depth <= 0:
            self.messages.append(self._cur)
            self._cur = None


def build_title(md_text, ch_title, pub_dt):
    clean = re.sub(r"\[([^\]]+)\]\([^)]+\)", r"\1", md_text)
    clean = clean.replace("**", "").replace("`", "").strip()
    for line in clean.splitlines():
        line = line.strip()
        if line:
            return line[:100]
    return f"{ch_title} {pub_dt.strftime('%Y-%m-%d %H:%M')}"


def scrape_channel(handle, lookback_days, tz_offset, max_pages):
    cutoff = datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(days=max(1, lookback_days))
    tz = datetime.timezone(datetime.timedelta(hours=tz_offset))
    before_id = 0
    out = []
    ch_title = handle
    for _ in range(max(1, max_pages)):
        url = f"https://t.me/s/{handle}" + (f"?before={before_id}" if before_id > 0 else "")
        req = urllib.request.Request(url, headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=20) as resp:
            page_html = resp.read(6 * 1024 * 1024).decode("utf-8", errors="replace")
        parser = TgWebParser()
        parser.feed(page_html)
        if parser.channel_title:
            ch_title = parser.channel_title
        if not parser.messages:
            break
        lowest_id = before_id
        has_recent = False
        for m in parser.messages:
            post_attr = m["data_post"]
            try:
                pid = int(post_attr.split("/")[-1])
                if lowest_id == 0 or pid < lowest_id:
                    lowest_id = pid
            except ValueError:
                pass
            dt_str = m["datetime"]
            try:
                pub_dt = datetime.datetime.fromisoformat(dt_str.replace("Z", "+00:00")).astimezone(datetime.timezone.utc)
            except Exception:
                pub_dt = datetime.datetime.now(datetime.timezone.utc)
            if pub_dt < cutoff:
                continue
            has_recent = True
            md_text = "".join(m["text_parts"]).strip()
            if not md_text and not m["media"]:
                continue
            post_url = f"https://t.me/{post_attr}"
            item = {
                "title": build_title(md_text, ch_title, pub_dt.astimezone(tz)),
                "summary": md_text.replace("\n", " ")[:220],
                "content": md_text,
                "content_type": "markdown",
                "render_type": "raw",
                "source": ch_title,
                "author": ch_title,
                "from_url": post_url,
                "published_at": pub_dt.isoformat(),
                "fingerprint": hashlib.sha256(("telegram_channel|" + post_url).encode("utf-8")).hexdigest(),
                "media": m["media"],
            }
            q_text = SPACE_RE.sub(" ", "".join(m["reply_text"])).strip()
            if q_text or m["reply_href"]:
                item["quotation"] = {
                    "author": m["reply_author"].strip(),
                    "content": q_text,
                    "url": m["reply_href"],
                }
            out.append(item)
        if not has_recent or lowest_id <= 1 or lowest_id == before_id:
            break
        before_id = lowest_id
    return out


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    channels = cfg.get("channels") or ["telegram"]
    if isinstance(channels, str):
        channels = [c.strip() for c in channels.splitlines() if c.strip()]
    handles = [extract_handle(c) for c in channels if extract_handle(c)]
    if not handles:
        print(json.dumps({"status": "error", "message": "no channels configured"}))
        return

    if task_id == "test":
        req = urllib.request.Request("https://t.me/s/" + handles[0], headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=15) as resp:
            if resp.status >= 400:
                print(json.dumps({"status": "error", "message": f"HTTP {resp.status}"}))
                return
        print(json.dumps({"status": "ok", "message": handles[0]}))
        return

    lookback = int(str(cfg.get("lookback_days") or "3"))
    tz_offset = int(str(cfg.get("timezone") or "0"))
    max_pages = int(str(cfg.get("max_pages") or "5"))

    out = []
    errors = []
    for h in handles:
        try:
            out.extend(scrape_channel(h, lookback, tz_offset, max_pages))
        except Exception as e:
            errors.append(f"{h}: {e}")
    if not out and errors:
        print(json.dumps({"status": "error", "message": "; ".join(errors)}))
        return
    print(json.dumps({"status": "ok", "data": out}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
