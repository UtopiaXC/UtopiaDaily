"""Build UtopiaDaily official store ZIP archives and store/store.json index."""

import datetime
import hashlib
import json
import pathlib
import zipfile

STORE_DIR = pathlib.Path(__file__).resolve().parent
PACKAGES_DIR = STORE_DIR / "packages"
RAW_BASE = "https://raw.githubusercontent.com/UtopiaXC/UtopiaDaily/main/store/"
REPO_HOMEPAGE = "https://github.com/UtopiaXC/UtopiaDaily"

SOURCES = [
    ("scrapers", "scraper"),
    ("push", "push"),
    ("themes/newspaper", "newspaper_theme"),
    ("themes/push", "push_theme"),
]

TAGS_BY_ID = {
    "telegram_channel": ["social", "telegram", "news"],
    "bilibili_ranking_and_update": ["video", "bilibili", "cn"],
    "bangumi_anime": ["anime", "bangumi", "cn"],
    "rss_feed": ["rss", "atom", "universal"],
    "github_trending": ["opensource", "github", "dev"],
    "foreverblog": ["blog", "indie", "cn"],
    "v2ex_hot": ["forum", "dev", "cn"],
    "hackernews": ["tech", "startup", "dev"],
    "sspai": ["productivity", "tech", "cn"],
    "ruanyifeng_weekly": ["weekly", "tech", "cn"],
    "oschina_news": ["opensource", "cn"],
    "ithome": ["hardware", "tech", "cn"],
    "webhook_pusher": ["webhook", "http"],
    "telegram_pusher": ["telegram", "bot"],
    "feishu_pusher": ["feishu", "bot", "cn"],
    "dingtalk_pusher": ["dingtalk", "bot", "cn"],
    "wecom_pusher": ["wecom", "bot", "cn"],
    "qq_onebot_pusher": ["qq", "onebot", "cn"],
    "discord_pusher": ["discord", "webhook"],
    "bark_pusher": ["ios", "apns", "mobile"],
    "gotify_pusher": ["self-hosted", "push"],
    "modern": ["masonry", "minimal", "waterfall"],
    "feed": ["timeline", "compact"],
    "push_modern": ["card", "digest", "email"],
}


def read_json(path: pathlib.Path):
    return json.loads(path.read_text(encoding="utf-8"))


def build_zip(pkg_dir: pathlib.Path, pkg_id: str, version: str) -> tuple[str, str]:
    PACKAGES_DIR.mkdir(parents=True, exist_ok=True)
    zip_name = f"{pkg_id}-{version}.zip"
    zip_path = PACKAGES_DIR / zip_name

    files = sorted(
        p for p in pkg_dir.rglob("*")
        if p.is_file() and "__pycache__" not in p.parts
    )
    with zipfile.ZipFile(zip_path, "w", compression=zipfile.ZIP_DEFLATED) as zf:
        for file_path in files:
            arcname = f"{pkg_id}/{file_path.relative_to(pkg_dir).as_posix()}"
            zf.write(file_path, arcname)

    sha256_hex = hashlib.sha256(zip_path.read_bytes()).hexdigest()
    return f"packages/{zip_name}", sha256_hex


def localized_meta(pkg_dir: pathlib.Path, manifest: dict, kind: str) -> tuple[dict, dict, str, str]:
    pkg_id = manifest["id"]
    locales_dir = pkg_dir / "locales"
    en_loc = read_json(locales_dir / "en_US.json") if (locales_dir / "en_US.json").exists() else {}

    prefix = "theme" if kind in ("newspaper_theme", "push_theme") else "module"
    name_key = f"{prefix}.{pkg_id}.name"
    desc_key = f"{prefix}.{pkg_id}.description"

    name_en = en_loc.get(name_key) or manifest.get("name") or pkg_id
    desc_en = en_loc.get(desc_key) or manifest.get("description") or ""

    name_i18n = {}
    desc_i18n = {}
    if locales_dir.exists():
        for loc_file in sorted(locales_dir.glob("*.json")):
            code = loc_file.stem
            loc_data = read_json(loc_file)
            name_i18n[code] = loc_data.get(name_key) or name_en
            desc_i18n[code] = loc_data.get(desc_key) or desc_en
    name_i18n.setdefault("en_US", name_en)
    desc_i18n.setdefault("en_US", desc_en)
    name_i18n.setdefault("zh_CN", name_en)
    desc_i18n.setdefault("zh_CN", desc_en)
    return name_i18n, desc_i18n, name_en, desc_en


MIN_CORE_FALLBACK = {
    "bangumi_anime": "0.2.2",
    "bilibili_ranking_and_update": "0.2.2",
    "telegram_channel": "0.2.4",
    "feed": "0.2.3",
    "modern": "0.2.3",
    "push_modern": "0.2.3",
}


def main():
    items = []
    for rel_root, expected_kind in SOURCES:
        root_dir = STORE_DIR / rel_root
        if not root_dir.exists():
            continue
        for pkg_dir in sorted(p for p in root_dir.iterdir() if p.is_dir()):
            manifest_path = pkg_dir / "manifest.json"
            if not manifest_path.exists():
                continue
            manifest = read_json(manifest_path)
            pkg_id = manifest["id"]
            version = manifest.get("version") or "0.0.1"
            kind = manifest.get("kind") or expected_kind
            rel_zip, sha256_hex = build_zip(pkg_dir, pkg_id, version)
            name_i18n, desc_i18n, name_en, desc_en = localized_meta(pkg_dir, manifest, kind)
            min_core = manifest.get("min_core_version") or MIN_CORE_FALLBACK.get(pkg_id, "0.2.0")

            entry = {
                "id": pkg_id,
                "kind": kind,
                "name": name_en,
                "name_i18n": name_i18n,
                "description": desc_en,
                "description_i18n": desc_i18n,
                "version": version,
                "min_core_version": min_core,
                "author": manifest.get("author") or "UtopiaXC",
                "runtime": manifest.get("runtime") or "",
                "has_taxonomy": bool(manifest.get("taxonomy")),
                "download_url": RAW_BASE + rel_zip,
                "sha256": sha256_hex,
                "tags": TAGS_BY_ID.get(pkg_id, []),
                "homepage": f"{REPO_HOMEPAGE}/tree/main/store/{rel_root}/{pkg_id}",
            }
            items.append(entry)

    index_obj = {
        "schema_version": 1,
        "generated_at": datetime.datetime.now(datetime.timezone.utc).replace(microsecond=0).isoformat().replace("+00:00", "Z"),
        "repository": {
            "name": "UtopiaDaily Official Store",
            "description": "Official UtopiaDaily scrapers, push channels, newspaper themes, and push templates",
            "homepage": REPO_HOMEPAGE,
            "maintainer": "UtopiaXC",
        },
        "items": items,
    }
    (STORE_DIR / "store.json").write_text(
        json.dumps(index_obj, ensure_ascii=False, indent=2) + "\n",
        encoding="utf-8",
    )
    print(f"Built {len(items)} store packages into {STORE_DIR / 'store.json'}")


if __name__ == "__main__":
    main()
