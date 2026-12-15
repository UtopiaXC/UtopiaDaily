import datetime
import hashlib
import html
import json
import sys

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


def fetch_calendar(ua):
    days = get_json("https://api.bgm.tv/calendar", ua) or []
    today_wd = ((datetime.datetime.now(datetime.timezone.utc).weekday()) % 7) + 1
    out = []
    now_iso = datetime.datetime.now(datetime.timezone.utc).isoformat()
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
            fp = hashlib.sha256(f"bangumi_cal|{sid}|{datetime.datetime.now(datetime.timezone.utc).strftime('%Y-%m-%d')}".encode("utf-8")).hexdigest()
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


def fetch_collections(cfg, ua, token):
    username = str(cfg.get("username") or "").strip()
    if not username:
        return []
    targets = []
    if as_bool(cfg.get("include_watching"), True):
        targets.append((3, "在看"))
    if as_bool(cfg.get("include_wish"), False):
        targets.append((1, "想看"))
    if as_bool(cfg.get("include_collect_airing"), True):
        targets.append((2, "看过"))
    if not targets:
        targets = [(3, "在看")]

    now_utc = datetime.datetime.now(datetime.timezone.utc)
    today_str = now_utc.strftime("%Y-%m-%d")
    recent_window = (now_utc - datetime.timedelta(days=14)).strftime("%Y-%m-%d")
    seen = set()
    out = []
    for col_type, label in targets:
        ep = f"https://api.bgm.tv/v0/users/{urllib.parse.quote(username)}/collections?subject_type=2&type={col_type}&limit=30"
        res = get_json(ep, ua, token)
        for row in (res.get("data") or []):
            sub = row.get("subject") or {}
            sid = int(sub.get("id") or row.get("subject_id") or 0)
            if not sid or sid in seen:
                continue
            seen.add(sid)
            name = str(sub.get("name_cn") or sub.get("name") or f"Subject {sid}").strip()
            orig = str(sub.get("name") or "").strip()
            imgs = sub.get("images") or {}
            img_url = str(imgs.get("large") or imgs.get("common") or "").strip()
            page_url = f"https://bgm.tv/subject/{sid}"
            latest_ep = None
            has_recent = False
            try:
                ep_res = get_json(f"https://api.bgm.tv/v0/episodes?subject_id={sid}&type=0&limit=100", ua, token)
                eps = sorted((ep_res.get("data") or []), key=lambda x: float(x.get("sort") or 0))
                for e in eps:
                    ad = str(e.get("airdate") or "").strip()
                    if not ad:
                        has_recent = True
                        continue
                    if ad <= today_str:
                        latest_ep = e
                    else:
                        has_recent = True
                if latest_ep and str(latest_ep.get("airdate") or "") >= recent_window:
                    has_recent = True
            except Exception:
                pass
            if col_type == 2 and not has_recent:
                continue
            if latest_ep:
                ep_num = int(latest_ep.get("sort") or 0)
                ep_title = str(latest_ep.get("name_cn") or latest_ep.get("name") or "").strip()
                title = f"{name} 第{ep_num}话" + (f" {ep_title}" if ep_title else "")
                summary = f"[{label}] 最新更新第{ep_num}话 · 放送日期 {latest_ep.get('airdate') or today_str}"
                fp_key = f"bangumi_col|{sid}|{ep_num}"
            else:
                title = f"[{label}] {name}"
                summary = str(sub.get("short_summary") or f"Bangumi #{sid}")[:220]
                fp_key = f"bangumi_col|{sid}|base"
            item = {
                "title": title,
                "summary": summary,
                "content": build_html(title, orig, summary, page_url, img_url),
                "content_type": "html",
                "render_type": "html",
                "source": "Bangumi Tracking",
                "author": username,
                "from_url": page_url,
                "published_at": now_utc.isoformat(),
                "fingerprint": hashlib.sha256(fp_key.encode("utf-8")).hexdigest(),
            }
            if img_url:
                item["media"] = [{"type": "image", "url": img_url}]
            out.append(item)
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
