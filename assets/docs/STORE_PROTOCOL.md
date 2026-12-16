# UtopiaDaily Extension Store Protocol

This document defines the index schema, package archive layout, security verification rules, and GitHub repository setup for third-party UtopiaDaily extension stores.

## 1. Overview

UtopiaDaily supports connecting one or more external HTTP/HTTPS JSON index URLs in the admin Extension Store. By default, UtopiaDaily seeds the official repository stored inside the `store/` directory of `https://github.com/UtopiaXC/UtopiaDaily` (`https://raw.githubusercontent.com/UtopiaXC/UtopiaDaily/main/store/store.json`). A single store repository can host four kinds of packages:

| Kind | Target Directory | Description |
| :--- | :--- | :--- |
| `scraper` | `plugins/scrapers/<id>/` | External news scraper plugin |
| `push` | `plugins/push/<id>/` | External push delivery channel plugin |
| `newspaper_theme` | `themes/newspaper/<id>/` | Frontend newspaper rendering theme |
| `push_theme` | `themes/push/<id>/` | Server-side push digest template theme |

## 2. `store.json` Index Schema (v1)

The URL configured by administrators must return UTF-8 JSON matching the following schema:

```json
{
  "schema_version": 1,
  "generated_at": "2026-12-14T00:00:00Z",
  "repository": {
    "name": "My Community Extensions",
    "description": "Third-party scrapers, pushers, and themes for UtopiaDaily",
    "homepage": "https://github.com/your-org/utopia-daily-extensions",
    "maintainer": "your-org"
  },
  "items": [
    {
      "id": "rss_custom_feed",
      "kind": "scraper",
      "name": "Custom RSS Scraper",
      "name_i18n": {
        "zh_CN": "自定义 RSS 抓取器",
        "en_US": "Custom RSS Scraper"
      },
      "description": "Scrapes Atom and RSS feeds via Node.js",
      "description_i18n": {
        "zh_CN": "基于 Node.js 的 Atom 与 RSS 抓取插件",
        "en_US": "Scrapes Atom and RSS feeds via Node.js"
      },
      "version": "1.0.0",
      "min_core_version": "0.2.0",
      "author": "your-name",
      "runtime": "node",
      "tags": ["rss", "news"],
      "download_url": "https://github.com/your-org/utopia-daily-extensions/releases/download/v1.0.0/rss_custom_feed-1.0.0.zip",
      "sha256": "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
      "homepage": "https://github.com/your-org/utopia-daily-extensions/tree/main/scrapers/rss_custom_feed",
      "preview_url": ""
    }
  ]
}
```

### Field Reference

- `schema_version` (`int`, required): Must be `1`.
- `repository` (`object`, required): Metadata describing the store source.
- `items` (`array`, required): List of available extension packages:
  - `id` (`string`, required): Unique single-segment identifier using `[a-z0-9_-]`. Must match `manifest.json`'s `id`.
  - `kind` (`string`, required): One of `scraper`, `push`, `newspaper_theme`, `push_theme`. Must match `manifest.json`'s `kind`.
  - `name` (`string`, required): Default display name.
  - `name_i18n` (`object`, optional): Map of locale code (`zh_CN`, `en_US`, etc.) to localized display name.
  - `description` (`string`, optional): Default summary text.
  - `description_i18n` (`object`, optional): Localized summary map.
  - `version` (`string`, required): Semantic version string such as `1.0.0`.
  - `min_core_version` (`string`, optional): Minimum UtopiaDaily core version required. Packages requiring a newer core version are marked incompatible and blocked from installation.
  - `author` (`string`, required): Author name or handle.
  - `runtime` (`string`, optional): Recommended for `scraper` and `push` items, e.g. `python`, `node`, `typescript`.
  - `has_taxonomy` (`boolean`, optional): True when a `scraper` plugin bundles an optional built-in `taxonomy` object in `manifest.json` for domain-specific classification.
  - `tags` (`string[]`, optional): Search keywords.
  - `download_url` (`string`, required): Direct HTTP or HTTPS URL to a `.zip` or `.tar.gz` archive, up to 50 MB.
  - `sha256` (`string`, recommended): Lowercase hex SHA-256 checksum of the archive file. When provided, UtopiaDaily aborts installation on mismatch.
  - `preview_url` (`string`, optional): Public preview image URL.

## 3. Archive Packaging Rules & Security

1. **Supported formats**: `.zip` or `.tar.gz` / `.tgz`.
2. **Root layout**: `manifest.json` must sit either at the archive root or inside one single top-level directory, for example:
   ```text
   rss_custom_feed-1.0.0.zip
   └── rss_custom_feed/
       ├── manifest.json
       ├── index.js
       ├── package.json
       └── locales/
           ├── en_US.json
           └── zh_CN.json
   ```
3. **Security restrictions enforced by UtopiaDaily**:
   - Path traversal entries such as `../` or absolute paths are rejected.
   - Symlinks and hardlinks inside archives are rejected.
   - Built-in module or theme IDs cannot be overwritten or uninstalled via the store.
   - Maximum index size is 4 MB; maximum archive size is 50 MB.

## 4. Setting Up a Separate GitHub Store Repository

### Recommended Repository Layout

```text
utopia-daily-extensions/
├── store.json
├── scripts/
│   └── build_index.py
├── scrapers/
│   └── my_scraper/
│       ├── manifest.json
│       ├── index.ts
│       ├── package.json
│       └── locales/
├── push/
│   └── my_webhook_push/
│       ├── manifest.json
│       └── main.py
├── themes/
│   ├── newspaper/
│   │   └── dark_editorial/
│   │       ├── manifest.json
│   │       └── index.html
│   └── push/
│       └── compact_digest/
│           ├── manifest.json
│           ├── template.html
│           ├── template.md
│           └── template.txt
└── .github/
    └── workflows/
        └── release-store.yml
```

### Example GitHub Actions Workflow

You can automate packaging every folder into `.zip` archives, computing `sha256`, uploading them to a GitHub Release, and publishing `store.json` on tag push or manual dispatch:

```yaml
name: Publish Extension Store

on:
  push:
    tags:
      - 'v*'
  workflow_dispatch:

permissions:
  contents: write

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Package extensions and generate store.json
        run: |
          mkdir -p dist
          python3 - <<'EOF'
          import hashlib, json, os, pathlib, zipfile

          repo = os.environ["GITHUB_REPOSITORY"]
          tag = os.environ.get("GITHUB_REF_NAME", "latest")
          if not tag.startswith("v"):
              tag = "latest"

          roots = [
              ("scraper", "scrapers"),
              ("push", "push"),
              ("newspaper_theme", "themes/newspaper"),
              ("push_theme", "themes/push"),
          ]
          items = []
          for kind, rel_root in roots:
              base = pathlib.Path(rel_root)
              if not base.exists():
                  continue
              for pkg_dir in sorted(p for p in base.iterdir() if p.is_dir()):
                  manifest_file = pkg_dir / "manifest.json"
                  if not manifest_file.exists():
                      continue
                  m = json.loads(manifest_file.read_text(encoding="utf-8"))
                  pkg_id = m["id"]
                  ver = m.get("version", "1.0.0")
                  zip_name = f"{pkg_id}-{ver}.zip"
                  zip_path = pathlib.Path("dist") / zip_name
                  with zipfile.ZipFile(zip_path, "w", zipfile.ZIP_DEFLATED) as zf:
                      for f in sorted(pkg_dir.rglob("*")):
                          if f.is_file():
                              zf.write(f, pathlib.Path(pkg_id) / f.relative_to(pkg_dir))
                  sha = hashlib.sha256(zip_path.read_bytes()).hexdigest()
                  items.append({
                      "id": pkg_id,
                      "kind": kind,
                      "name": m.get("name", pkg_id),
                      "description": m.get("description", ""),
                      "version": ver,
                      "author": m.get("author", "community"),
                      "runtime": m.get("runtime", ""),
                      "download_url": f"https://github.com/{repo}/releases/download/{tag}/{zip_name}",
                      "sha256": sha,
                  })

          index = {
              "schema_version": 1,
              "repository": {
                  "name": repo.split("/")[-1],
                  "homepage": f"https://github.com/{repo}"
              },
              "items": items
          }
          pathlib.Path("dist/store.json").write_text(json.dumps(index, indent=2, ensure_ascii=False), encoding="utf-8")
          EOF

      - name: Upload Release Assets
        uses: softprops/action-gh-release@v2
        with:
          files: dist/*
```

Once published, administrators can paste the raw `store.json` release asset URL, such as `https://github.com/<owner>/<repo>/releases/latest/download/store.json`, directly into the UtopiaDaily Store Sources manager.
