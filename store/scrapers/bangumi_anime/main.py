import datetime
import hashlib
import html
import json
import os
import sys

try:
    from zoneinfo import ZoneInfo
except Exception:
    ZoneInfo = None

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.parse
import urllib.request

DEFAULT_UA = "UtopiaXC/UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"


def as_bool(v, default=False):
    if isinstance(v, bool):
        return v
    if v is None:
        return default
    return str(v).strip().lower() in ("true", "1", "yes")


def get_json(url, ua, token=""):
    headers = {"User-Agent": ua or DEFAULT_UA, "Accept": "application/json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(url, headers=headers)
    with urllib.request.urlopen(req, timeout=20) as resp:
        return json.loads(resp.read().decode("utf-8", errors="replace"))


def build_html(title, orig_name, summary, page_url, img_url):
    parts = ['<div class="bangumi-card">']
    if img_url:
        parts.append(f'<p><img src="{html.escape(img_url)}" alt="{html.escape(title)}" style="max-width:240px;border-radius:4px;" /></p>')
    if orig_name and orig_name != title:
        parts.append(f'<p style="color:#666;font-size:13px;">{html.escape(orig_name)}</p>')
    if summary:
        parts.append(f'<p>{html.escape(summary)}</p>')
    if page_url:
        sid = page_url.rstrip("/").split("/")[-1]
        parts.append(f'<p><a href="{html.escape(page_url)}" target="_blank" rel="noopener noreferrer">Bangumi Subject #{html.escape(sid)}</a></p>')
    parts.append("</div>")
    return "".join(parts)


def local_now():
    tz_name = str(os.environ.get("TZ") or "").strip()
    if tz_name and ZoneInfo is not None:
        try:
            return datetime.datetime.now(ZoneInfo(tz_name))
        except Exception:
            pass
    return datetime.datetime.now().astimezone()


def format_ep_num(raw):
    try:
        val = float(raw or 0)
        if val.is_integer():
            return str(int(val))
        return str(val).rstrip("0").rstrip(".")
    except Exception:
        return str(raw or "0")


def fetch_calendar(ua):
    days = get_json("https://api.bgm.tv/calendar", ua) or []
    now_local = local_now()
    today_wd = ((now_local.weekday()) % 7) + 1
    out = []
    now_iso = now_local.isoformat()
    for day in days:
        wd = (day.get("weekday") or {})
        wd_id = int(wd.get("id") or 0)
        wd_cn = wd.get("cn") or wd.get("en") or ""
        if days and wd_id != today_wd and len(days) > 1:
            continue
        for sub in day.get("items") or []:
            sid = int(sub.get("id") or 0)
            if not sid:
                continue
            title = str(sub.get("name_cn") or sub.get("name") or f"Subject {sid}").strip()
            orig = str(sub.get("name") or "").strip()
            page_url = str(sub.get("url") or f"https://bgm.tv/subject/{sid}").strip()
            imgs = sub.get("images") or {}
            img_url = str(imgs.get("large") or imgs.get("common") or imgs.get("medium") or "").strip()
            if img_url.startswith("//"):
                img_url = "https:" + img_url
            air_date = str(sub.get("air_date") or "").strip()
            score = ((sub.get("rating") or {}).get("score")) or 0
            summary = f"{wd_cn} | 开播: {air_date}" if air_date else wd_cn
            if score:
                summary += f" | 评分: {score}"
            fp = hashlib.sha256(f"bangumi_cal|{sid}|{now_local.strftime('%Y-%m-%d')}".encode("utf-8")).hexdigest()
            item = {
                "title": f"[{wd_cn}] {title}" if wd_cn else title,
                "summary": summary,
                "content": build_html(title, orig, summary, page_url, img_url),
                "content_type": "html",
                "render_type": "html",
                "source": "Bangumi Daily",
                "author": "Bangumi",
                "from_url": page_url,
                "published_at": now_iso,
                "fingerprint": fp,
            }
            if img_url:
                item["media"] = [{"type": "image", "url": img_url}]
            out.append(item)
    return out


def fetch_subject_today_episodes(sid, ua, token, today_str):
    page_size = 100
    first_page = get_json(f"https://api.bgm.tv/v0/episodes?subject_id={sid}&type=0&limit={page_size}&offset=0", ua, token)
    eps = list(first_page.get("data") or [])
    total = int(first_page.get("total") or len(eps))
    if total > page_size:
        last_offset = ((total - 1) // page_size) * page_size
        # Walk backwards from the end so long-running series find today's episodes immediately
        for offset in range(last_offset, 0, -page_size):
            page = get_json(f"https://api.bgm.tv/v0/episodes?subject_id={sid}&type=0&limit={page_size}&offset={offset}", ua, token)
            rows = list(page.get("data") or [])
            eps.extend(rows)
            if total > 300:
                airdates = [str(r.get("airdate") or "").strip() for r in rows if str(r.get("airdate") or "").strip()]
                if airdates and max(airdates) < today_str and any(r.get("airdate") for r in rows):
                    # Check if we already passed today's window once sorted episodes move earlier than today_str
                    if max(airdates) < today_str and offset < last_offset - page_size:
                        break
    matched = [e for e in eps if str(e.get("airdate") or "").strip() == today_str]
    matched.sort(key=lambda x: float(x.get("sort") or x.get("ep") or 0))
    return matched


def fetch_collections(cfg, ua, token):
    username = str(cfg.get("username") or "").strip()
    if not username:
        return []
    targets = []
    if as_bool(cfg.get("include_watching"), True):
        targets.append((3, "在看"))
    if as_bool(cfg.get("include_wish"), True):
        targets.append((1, "想看"))
    if not targets:
        return []

    now_local = local_now()
    today_str = now_local.strftime("%Y-%m-%d")
    now_iso = now_local.isoformat()
    seen_subjects = set()
    out = []
    page_limit = 50

    for col_type, label in targets:
        offset = 0
        while True:
            ep = f"https://api.bgm.tv/v0/users/{urllib.parse.quote(username)}/collections?subject_type=2&type={col_type}&limit={page_limit}&offset={offset}"
            res = get_json(ep, ua, token)
            rows = list(res.get("data") or [])
            if not rows:
                break
            total = int(res.get("total") or 0)
            for row in rows:
                sub = row.get("subject") or {}
                sid = int(sub.get("id") or row.get("subject_id") or 0)
                if not sid or sid in seen_subjects:
                    continue
                seen_subjects.add(sid)
                try:
                    today_eps = fetch_subject_today_episodes(sid, ua, token, today_str)
                except Exception:
                    today_eps = []
                if not today_eps:
                    continue

                name = str(sub.get("name_cn") or sub.get("name") or f"Subject {sid}").strip()
                orig = str(sub.get("name") or "").strip()
                imgs = sub.get("images") or {}
                img_url = str(imgs.get("large") or imgs.get("common") or "").strip()
                if img_url.startswith("//"):
                    img_url = "https:" + img_url
                page_url = f"https://bgm.tv/subject/{sid}"

                for today_ep in today_eps:
                    ep_num_str = format_ep_num(today_ep.get("sort") or today_ep.get("ep") or 0)
                    ep_title = str(today_ep.get("name_cn") or today_ep.get("name") or "").strip()
                    title = f"{name} 第{ep_num_str}话" + (f" {ep_title}" if ep_title else "")
                    summary = f"[{label}] 今日更新第{ep_num_str}话 · 放送日期 {today_str}"
                    ep_id = today_ep.get("id") or ep_num_str
                    fp_key = f"bangumi_col|{sid}|{ep_id}|{today_str}"
                    item = {
                        "title": title,
                        "summary": summary,
                        "content": build_html(title, orig, summary, page_url, img_url),
                        "content_type": "html",
                        "render_type": "html",
                        "source": "Bangumi Tracking",
                        "author": username,
                        "from_url": page_url,
                        "published_at": now_iso,
                        "fingerprint": hashlib.sha256(fp_key.encode("utf-8")).hexdigest(),
                    }
                    if img_url:
                        item["media"] = [{"type": "image", "url": img_url}]
                    out.append(item)

            offset += len(rows)
            if len(rows) < page_limit or (total > 0 and offset >= total):
                break
    return out


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    ua = str(cfg.get("user_agent") or DEFAULT_UA).strip()
    token = str(cfg.get("access_token") or "").strip()
    username = str(cfg.get("username") or "").strip()

    if task_id == "test":
        get_json("https://api.bgm.tv/calendar", ua)
        if username:
            get_json("https://api.bgm.tv/v0/users/" + urllib.parse.quote(username), ua, token)
        print(json.dumps({"status": "ok", "message": "Bangumi API verified"}))
        return

    if task_id == "fetch_collections":
        data = fetch_collections(cfg, ua, token)
    else:
        data = fetch_calendar(ua)
    print(json.dumps({"status": "ok", "data": data}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
