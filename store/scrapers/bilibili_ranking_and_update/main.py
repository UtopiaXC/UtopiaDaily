import datetime
import hashlib
import hmac
import html
import http.cookiejar
import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import time
import urllib.parse
import urllib.request

DESKTOP_UA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
MIXIN_TAB = [
    46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35, 27, 43, 5, 49,
    33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13, 37, 48, 7, 16, 24, 55, 40,
    61, 26, 17, 0, 1, 60, 51, 30, 4, 22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11,
    36, 20, 34, 44, 52,
]


def norm_url(raw):
    s = str(raw or "").strip()
    if s.startswith("//"):
        return "https:" + s
    if s.startswith("http://"):
        return "https://" + s[len("http://"):]
    return s


def build_opener(raw_cookie):
    jar = http.cookiejar.CookieJar()
    if raw_cookie:
        for part in raw_cookie.split(";"):
            part = part.strip()
            if "=" not in part:
                continue
            name, val = part.split("=", 1)
            name = name.strip()
            if not name:
                continue
            ck = http.cookiejar.Cookie(
                version=0, name=name, value=val.strip(), port=None, port_specified=False,
                domain=".bilibili.com", domain_specified=True, domain_initial_dot=True,
                path="/", path_specified=True, secure=False, expires=None, discard=True,
                comment=None, comment_url=None, rest={}, rfc2109=False,
            )
            jar.set_cookie(ck)
    return urllib.request.build_opener(urllib.request.HTTPCookieProcessor(jar)), jar


def request_json(opener, url, referer="https://www.bilibili.com/", method="GET"):
    headers = {
        "User-Agent": DESKTOP_UA,
        "Referer": referer,
        "Origin": "https://www.bilibili.com",
        "Accept": "application/json, text/plain, */*",
        "Accept-Language": "zh-CN,zh;q=0.9,en;q=0.8",
    }
    req = urllib.request.Request(url, headers=headers, method=method)
    with opener.open(req, timeout=20) as resp:
        return json.loads(resp.read(4 * 1024 * 1024).decode("utf-8", errors="replace"))


def warm_cookies(opener, raw_cookie):
    try:
        req = urllib.request.Request("https://www.bilibili.com/", headers={"User-Agent": DESKTOP_UA})
        with opener.open(req, timeout=12):
            pass
    except Exception:
        pass
    try:
        request_json(opener, "https://api.bilibili.com/x/frontend/finger/spi")
    except Exception:
        pass
    csrf = ""
    for part in (raw_cookie or "").split(";"):
        if "=" in part:
            k, v = part.split("=", 1)
            if k.strip() == "bili_jct":
                csrf = v.strip()
                break
    try:
        ts = str(int(time.time()))
        hex_sign = hmac.new(b"XgwSnGZ1p", ("ts" + ts).encode("utf-8"), hashlib.sha256).hexdigest()
        ep = "https://api.bilibili.com/bapis/bilibili.api.ticket.v1.Ticket/GenWebTicket?" + urllib.parse.urlencode({
            "key_id": "ec02",
            "hexsign": hex_sign,
            "context[ts]": ts,
            "csrf": csrf,
        })
        request_json(opener, ep, method="POST")
    except Exception:
        pass


def get_wbi_keys(opener):
    data = request_json(opener, "https://api.bilibili.com/x/web-interface/nav")
    wbi = (data.get("data") or {}).get("wbi_img") or {}
    img = str(wbi.get("img_url") or "").rsplit("/", 1)[-1].split(".")[0]
    sub = str(wbi.get("sub_url") or "").rsplit("/", 1)[-1].split(".")[0]
    if not img or not sub:
        raise RuntimeError("missing wbi_img keys")
    raw_key = img + sub
    return "".join(raw_key[i] for i in MIXIN_TAB if i < len(raw_key))[:32]


def sign_wbi(params, mixin_key):
    params = dict(params)
    params["wts"] = str(int(time.time()))
    filtered = {
        k: re_sub_wbi(str(v))
        for k, v in sorted(params.items())
    }
    query = urllib.parse.urlencode(filtered)
    filtered["w_rid"] = hashlib.md5((query + mixin_key).encode("utf-8")).hexdigest()
    return urllib.parse.urlencode(filtered)


def re_sub_wbi(val):
    return "".join(ch for ch in val if ch not in "!'()*")


def build_video_item(bvid, title, desc, author, pic, pub_ts, fp_prefix="bilibili_update", extra_summary=""):
    video_url = "https://www.bilibili.com/video/" + bvid
    iframe = (
        f'<div class="bilibili-video"><div style="position:relative;padding-bottom:56.25%;height:0;overflow:hidden;border-radius:8px;margin-bottom:10px;">'
        f'<iframe src="https://player.bilibili.com/player.html?bvid={html.escape(bvid)}&autoplay=0" scrolling="no" frameborder="0" allowfullscreen="true" style="position:absolute;top:0;left:0;width:100%;height:100%;"></iframe>'
        f'</div>'
    )
    if extra_summary:
        iframe += f'<p style="font-size:13px;color:#555;">{html.escape(extra_summary)}</p>'
    iframe += f'<p>{html.escape(desc)}</p></div>'
    pub = (
        datetime.datetime.fromtimestamp(int(pub_ts), tz=datetime.timezone.utc).isoformat()
        if pub_ts else datetime.datetime.now(datetime.timezone.utc).isoformat()
    )
    item = {
        "title": title or bvid,
        "summary": (desc or title)[:220],
        "content": iframe,
        "content_type": "html",
        "render_type": "html",
        "source": author or "Bilibili",
        "author": author,
        "from_url": video_url,
        "published_at": pub,
        "fingerprint": hashlib.sha256(f"{fp_prefix}|{bvid}".encode("utf-8")).hexdigest(),
    }
    if pic:
        item["media"] = [{"type": "image", "url": norm_url(pic)}]
    return item


def fetch_ranking(opener, limit):
    res = request_json(opener, "https://api.bilibili.com/x/web-interface/ranking/v2?rid=0&type=all")
    if res.get("code") != 0:
        raise RuntimeError(f"bilibili ranking error {res.get('code')}: {res.get('message')}")
    items = (res.get("data") or {}).get("list") or []
    out = []
    for v in items[: max(1, limit)]:
        bvid = str(v.get("bvid") or "").strip()
        if not bvid:
            continue
        stat = v.get("stat") or {}
        extra = f"Views: {int(stat.get('view') or 0)} | Likes: {int(stat.get('like') or 0)} | Coins: {int(stat.get('coin') or 0)} | Comments: {int(stat.get('reply') or 0)}"
        author = str((v.get("owner") or {}).get("name") or "").strip()
        item = build_video_item(
            bvid, str(v.get("title") or "").strip(), str(v.get("desc") or "").strip(),
            author, v.get("pic"), v.get("pubdate") or 0, "bilibili_ranking", extra,
        )
        item["source"] = "Bilibili Hot"
        out.append(item)
    return out


def extract_uid(raw):
    text = str(raw or "").strip()
    if "|" in text:
        text = text.split("|", 1)[0].strip()
    return text


def fetch_uploader_videos(opener, uid, mixin_key, cutoff_ts=0):
    qs = sign_wbi({
        "mid": uid,
        "ps": "20",
        "tid": "0",
        "pn": "1",
        "keyword": "",
        "order": "pubdate",
        "platform": "web",
        "web_location": "1550101",
        "order_avoided": "true",
    }, mixin_key)
    ref = f"https://space.bilibili.com/{uid}/video"
    res = request_json(opener, "https://api.bilibili.com/x/space/wbi/arc/search?" + qs, referer=ref)
    if res.get("code") != 0:
        raise RuntimeError(f"wbi search error {res.get('code')}: {res.get('message')}")
    vlist = (((res.get("data") or {}).get("list") or {}).get("vlist")) or []
    out = []
    for v in vlist:
        if not v.get("bvid"):
            continue
        created = int(v.get("created") or 0)
        if cutoff_ts > 0 and created < cutoff_ts:
            continue
        out.append(build_video_item(
            str(v.get("bvid") or ""), str(v.get("title") or ""), str(v.get("description") or ""),
            str(v.get("author") or f"Bilibili UP {uid}"), v.get("pic"), created,
        ))
    return out


def fetch_uploader_dynamics(opener, uid, cutoff_ts=0):
    q = urllib.parse.urlencode({
        "host_mid": uid,
        "offset": "",
        "timezone_offset": "-480",
        "platform": "web",
        "web_location": "333.1387",
        "features": "itemOpusStyle,listOnlyfans,opusBigCover,onlyfansVote",
    })
    ref = f"https://space.bilibili.com/{uid}/dynamic"
    res = request_json(opener, "https://api.bilibili.com/x/polymer/web-dynamic/v1/feed/space?" + q, referer=ref)
    if res.get("code") != 0:
        raise RuntimeError(f"dynamic error {res.get('code')}: {res.get('message')}")
    out = []
    for it in (res.get("data") or {}).get("items") or []:
        if it.get("type") != "DYNAMIC_TYPE_AV":
            continue
        mods = it.get("modules") or {}
        ma = mods.get("module_author") or {}
        pub_ts = int(ma.get("pub_ts") or 0)
        if cutoff_ts > 0 and pub_ts < cutoff_ts:
            continue
        arc = ((mods.get("module_dynamic") or {}).get("major") or {}).get("archive") or {}
        bvid = str(arc.get("bvid") or "").strip()
        if not bvid:
            continue
        author = str(ma.get("name") or f"Bilibili UP {uid}").strip()
        out.append(build_video_item(
            bvid, str(arc.get("title") or ""), str(arc.get("desc") or ""),
            author, arc.get("cover"), pub_ts,
        ))
    return out


def fetch_updates(opener, uids, raw_cookie, lookback_days=1):
    if not uids:
        return []
    days = max(1, int(lookback_days or 1))
    cutoff_ts = int(time.time()) - days * 86400
    warm_cookies(opener, raw_cookie)
    mixin_key = ""
    try:
        mixin_key = get_wbi_keys(opener)
    except Exception:
        pass
    out = []
    errors = []
    for uid in uids:
        try:
            if mixin_key:
                try:
                    out.extend(fetch_uploader_videos(opener, uid, mixin_key, cutoff_ts))
                    continue
                except Exception:
                    pass
            out.extend(fetch_uploader_dynamics(opener, uid, cutoff_ts))
        except Exception as e:
            errors.append(f"UID {uid}: {e}")
    if not out and errors:
        raise RuntimeError("; ".join(errors))
    return out


def action_qr_login(opener):
    res = request_json(
        opener,
        "https://passport.bilibili.com/x/passport-login/web/qrcode/generate",
        referer="https://passport.bilibili.com/login",
    )
    if res.get("code") != 0 or not (res.get("data") or {}).get("qrcode_key") or not (res.get("data") or {}).get("url"):
        raise RuntimeError(f"bilibili qr generate failed ({res.get('code')}): {res.get('message')}")
    data = res["data"]
    return {"url": str(data["url"]), "qrcode_key": str(data["qrcode_key"])}


def action_qr_poll(opener, jar, payload):
    qrcode_key = str((payload or {}).get("qrcode_key") or "").strip()
    if not qrcode_key:
        raise RuntimeError("qrcode_key is required")
    poll_url = "https://passport.bilibili.com/x/passport-login/web/qrcode/poll?" + urllib.parse.urlencode({
        "qrcode_key": qrcode_key,
    })
    res = request_json(opener, poll_url, referer="https://passport.bilibili.com/login")
    if res.get("code") != 0:
        raise RuntimeError(f"bilibili qr poll failed ({res.get('code')}): {res.get('message')}")
    data = res.get("data") or {}
    status_code = int(data.get("code") if data.get("code") is not None else -1)
    if status_code == 86101:
        return {"status": "waiting"}
    if status_code == 86090:
        return {"status": "scanned"}
    if status_code == 86038:
        return {"status": "expired"}
    if status_code != 0:
        raise RuntimeError(f"bilibili qr status {status_code}: {data.get('message')}")

    cookie_map = {}
    for ck in jar:
        if ck.name and ck.value:
            cookie_map[ck.name] = ck.value
    redirect_url = str(data.get("url") or "").strip()
    if redirect_url:
        parsed = urllib.parse.urlparse(redirect_url)
        qs = urllib.parse.parse_qs(parsed.query)
        for key in ("DedeUserID", "DedeUserID__ckMd5", "SESSDATA", "bili_jct", "sid"):
            vals = qs.get(key)
            if vals and vals[0] and key not in cookie_map:
                cookie_map[key] = vals[0]
    if not cookie_map:
        raise RuntimeError("bilibili qr confirmed without cookies")

    ordered_names = ("SESSDATA", "bili_jct", "DedeUserID", "DedeUserID__ckMd5", "sid")
    parts = []
    seen = set()
    for name in ordered_names:
        if name in cookie_map:
            parts.append(f"{name}={cookie_map[name]}")
            seen.add(name)
    for name in sorted(cookie_map.keys()):
        if name not in seen:
            parts.append(f"{name}={cookie_map[name]}")
    cookie_str = "; ".join(parts)
    return {
        "status": "confirmed",
        "config_patch": {"cookie": cookie_str},
    }


def action_resolve_uploader(opener, raw_cookie, payload):
    raw_val = str((payload or {}).get("value") or "").strip()
    uid = extract_uid(raw_val)
    if not uid or not uid.isdigit():
        raise RuntimeError("invalid uploader UID")
    name = ""
    try:
        res = request_json(
            opener,
            "https://api.bilibili.com/x/web-interface/card?" + urllib.parse.urlencode({"mid": uid, "photo": "false"}),
            referer=f"https://space.bilibili.com/{uid}",
        )
        if res.get("code") == 0:
            card = ((res.get("data") or {}).get("card")) or {}
            name = str(card.get("name") or "").strip()
    except Exception:
        name = ""

    if not name:
        try:
            warm_cookies(opener, raw_cookie)
            mixin_key = get_wbi_keys(opener)
            if mixin_key:
                qs = sign_wbi({"mid": uid, "platform": "web", "web_location": "1550101"}, mixin_key)
                res = request_json(
                    opener,
                    "https://api.bilibili.com/x/space/wbi/acc/info?" + qs,
                    referer=f"https://space.bilibili.com/{uid}",
                )
                if res.get("code") == 0:
                    name = str(((res.get("data") or {}).get("name")) or "").strip()
        except Exception:
            pass

    item = f"{uid}|{name}" if name else uid
    return {"uid": uid, "name": name, "item": item}


def action_import_followings(opener, raw_cookie):
    if not raw_cookie:
        raise RuntimeError("Please sign in or configure Bilibili cookie first")
    warm_cookies(opener, raw_cookie)
    nav_res = request_json(opener, "https://api.bilibili.com/x/web-interface/nav")
    nav_data = nav_res.get("data") or {}
    if nav_res.get("code") != 0 or not nav_data.get("isLogin") or not nav_data.get("mid"):
        raise RuntimeError("Bilibili session is invalid or not logged in; please scan QR code again")
    self_mid = str(int(nav_data["mid"]))

    items = []
    seen = set()
    for page in range(1, 11):
        qs = urllib.parse.urlencode({
            "vmid": self_mid,
            "pn": str(page),
            "ps": "50",
            "order": "desc",
        })
        res = request_json(
            opener,
            "https://api.bilibili.com/x/relation/followings?" + qs,
            referer=f"https://space.bilibili.com/{self_mid}/fans/follow",
        )
        if res.get("code") != 0:
            if page == 1:
                raise RuntimeError(f"failed to fetch followings ({res.get('code')}): {res.get('message')}")
            break
        data = res.get("data") or {}
        entries = data.get("list") or []
        if not entries:
            break
        for entry in entries:
            mid = entry.get("mid")
            if not mid:
                continue
            uid = str(int(mid))
            if uid in seen:
                continue
            seen.add(uid)
            uname = str(entry.get("uname") or "").strip()
            items.append(f"{uid}|{uname}" if uname else uid)
        total = int(data.get("total") or 0)
        if page * 50 >= total and total > 0:
            break
        if len(entries) < 50:
            break
    return {"items": items, "count": len(items)}


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    payload = inp.get("payload") or {}
    raw_cookie = str(cfg.get("cookie") or "").strip()
    opener, jar = build_opener(raw_cookie)

    if task_id == "action:qr_login":
        print(json.dumps({"status": "ok", "data": action_qr_login(opener)}, ensure_ascii=False))
        return
    if task_id == "action:qr_poll":
        print(json.dumps({"status": "ok", "data": action_qr_poll(opener, jar, payload)}, ensure_ascii=False))
        return
    if task_id == "action:resolve_uploader":
        print(json.dumps({"status": "ok", "data": action_resolve_uploader(opener, raw_cookie, payload)}, ensure_ascii=False))
        return
    if task_id == "action:import_followings":
        print(json.dumps({"status": "ok", "data": action_import_followings(opener, raw_cookie)}, ensure_ascii=False))
        return
    try:
        limit = int(str(cfg.get("ranking_limit") or "20"))
    except ValueError:
        limit = 20
    try:
        lookback_days = max(1, int(str(cfg.get("update_lookback_days") or "1")))
    except ValueError:
        lookback_days = 1
    raw_uids = cfg.get("uploader_id") or []
    if isinstance(raw_uids, str):
        raw_uids = [u.strip() for u in raw_uids.splitlines() if u.strip()]
    uids = []
    seen_uids = set()
    for entry in raw_uids:
        uid = extract_uid(entry)
        if uid and uid not in seen_uids:
            seen_uids.add(uid)
            uids.append(uid)

    if task_id == "test":
        fetch_ranking(opener, 1)
        if uids:
            warm_cookies(opener, raw_cookie)
            fetch_uploader_dynamics(opener, uids[0], cutoff_ts=0)
        print(json.dumps({"status": "ok", "message": "Bilibili API verified"}))
        return

    if task_id == "fetch_update":
        data = fetch_updates(opener, uids, raw_cookie, lookback_days)
    else:
        data = fetch_ranking(opener, limit)
    print(json.dumps({"status": "ok", "data": data}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
