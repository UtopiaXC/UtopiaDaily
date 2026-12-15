import datetime
import hashlib
import json
import sys

def _ensure_utf8_stdio():
    for s in (sys.stdin, sys.stdout, sys.stderr):
        if hasattr(s, 'reconfigure'):
            s.reconfigure(encoding='utf-8', errors='replace')


_ensure_utf8_stdio()
import urllib.parse
import urllib.request

UA = "UtopiaDaily/0.0.1 (+https://github.com/UtopiaXC/UtopiaDaily)"


def search_repos(languages, lookback_days, min_stars, per_page, token):
    cutoff = (datetime.datetime.now(datetime.timezone.utc) - datetime.timedelta(days=max(1, lookback_days))).strftime("%Y-%m-%d")
    q_parts = [f"created:>={cutoff}", f"stars:>={max(1, min_stars)}"]
    for lang in languages:
        lang = str(lang).strip()
        if lang:
            q_parts.append(f"language:{lang}")
    endpoint = "https://api.github.com/search/repositories?sort=stars&order=desc&per_page={}&q={}".format(
        max(1, min(50, per_page)),
        urllib.parse.quote(" ".join(q_parts)),
    )
    headers = {"User-Agent": UA, "Accept": "application/vnd.github+json"}
    if token:
        headers["Authorization"] = "Bearer " + token
    req = urllib.request.Request(endpoint, headers=headers)
    with urllib.request.urlopen(req, timeout=20) as resp:
        data = json.loads(resp.read().decode("utf-8", errors="replace"))
    return data.get("items") or []


def run():
    inp = json.load(sys.stdin)
    task_id = str(inp.get("task_id") or "").strip()
    cfg = inp.get("config") or {}
    langs = cfg.get("languages") or []
    if isinstance(langs, str):
        langs = [x.strip() for x in langs.splitlines() if x.strip()]
    try:
        days = int(str(cfg.get("lookback_days") or "7"))
    except ValueError:
        days = 7
    try:
        min_stars = int(str(cfg.get("min_stars") or "50"))
    except ValueError:
        min_stars = 50
    try:
        max_items = int(str(cfg.get("max_items") or "20"))
    except ValueError:
        max_items = 20
    token = str(cfg.get("github_token") or "").strip()

    repos = search_repos(langs, days, min_stars, 5 if task_id == "test" else max_items, token)
    if task_id == "test":
        print(json.dumps({"status": "ok", "message": f"fetched {len(repos)} repositories"}))
        return

    out = []
    for rp in repos:
        full_name = str(rp.get("full_name") or "").strip()
        if not full_name:
            continue
        desc = str(rp.get("description") or "").strip()
        lang = str(rp.get("language") or "").strip()
        stars = int(rp.get("stargazers_count") or 0)
        forks = int(rp.get("forks_count") or 0)
        owner = str((rp.get("owner") or {}).get("login") or "").strip()
        topics = [str(t).strip() for t in (rp.get("topics") or []) if str(t).strip()]
        summary = f"Stars: {stars} | Language: {lang or 'N/A'}" + (f" | {desc}" if desc else "")
        body_lines = [f"**{full_name}**" + (f" `{lang}`" if lang else ""), ""]
        if desc:
            body_lines.extend([desc, ""])
        body_lines.append(f"Stars: {stars} | Forks: {forks}")
        if topics:
            body_lines.append("Topics: " + ", ".join(topics[:8]))
        pub = str(rp.get("pushed_at") or rp.get("created_at") or datetime.datetime.now(datetime.timezone.utc).isoformat())
        out.append({
            "title": f"{full_name}: {desc[:60]}" if desc else full_name,
            "summary": summary[:240],
            "content": "\n".join(body_lines),
            "content_type": "markdown",
            "render_type": "raw",
            "source": "GitHub Trending",
            "author": owner,
            "from_url": str(rp.get("html_url") or ""),
            "published_at": pub,
            "fingerprint": hashlib.sha256(f"github_trending|{full_name}".encode("utf-8")).hexdigest(),
        })
        if max_items > 0 and len(out) >= max_items:
            break

    print(json.dumps({"status": "ok", "data": out}, ensure_ascii=False))


if __name__ == "__main__":
    try:
        run()
    except Exception as exc:
        print(json.dumps({"status": "error", "message": str(exc)}))
