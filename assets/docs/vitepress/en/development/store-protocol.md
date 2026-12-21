# Store Protocol

This specification defines the `store.json` index schema, archive packaging rules, security constraints, and GitHub Actions automation for third-party Utopia Daily extension stores.

## `store.json` Index Schema (v1)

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
      "has_taxonomy": false,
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

| Field | Type | Required | Description |
| --- | --- | --- | --- |
| `schema_version` | `int` | Yes | Must be `1` |
| `repository` | `object` | Yes | Repository metadata |
| `items[].id` | `string` | Yes | Unique single-segment `[a-z0-9_-]` matching `manifest.json` |
| `items[].kind` | `string` | Yes | One of `scraper`, `push`, `newspaper_theme`, `push_theme` |
| `items[].name` | `string` | Yes | Default display name |
| `items[].name_i18n` | `object` | No | Localized display names |
| `items[].description` | `string` | No | Default summary |
| `items[].description_i18n` | `object` | No | Localized summaries |
| `items[].version` | `string` | Yes | Semantic version string |
| `items[].min_core_version` | `string` | No | Minimum required Utopia Daily core version |
| `items[].author` | `string` | Yes | Author name or handle |
| `items[].runtime` | `string` | No | `python`, `node`, or `typescript` |
| `items[].has_taxonomy` | `boolean` | No | True when a scraper bundles a `taxonomy` block |
| `items[].tags` | `string[]` | No | Search keywords |
| `items[].download_url` | `string` | Yes | HTTP/HTTPS archive link up to 50 MB |
| `items[].sha256` | `string` | Recommended | Lowercase hex SHA-256 digest |
| `items[].preview_url` | `string` | No | Public preview image URL |

## Archive Rules & Security

- Formats: `.zip`, `.tar.gz`, `.tgz`.
- Layout: `manifest.json` at archive root or inside one single top-level directory.
- Restrictions: Rejects `../` traversal, absolute paths, symlinks, and hardlinks; max index size `4 MB`, max archive size `50 MB`; built-in IDs cannot be overwritten or uninstalled.

## Recommended Repository Layout

```text
utopia-daily-extensions/
├── store.json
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

## GitHub Actions Publishing Workflow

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
          pathlib.Path("dist/store.json").write_text(
              json.dumps(index, indent=2, ensure_ascii=False),
              encoding="utf-8",
          )
          EOF

      - name: Upload Release Assets
        uses: softprops/action-gh-release@v2
        with:
          files: dist/*
```

Once published, paste `https://github.com/<owner>/<repo>/releases/latest/download/store.json` into the Utopia Daily Store Sources manager.
