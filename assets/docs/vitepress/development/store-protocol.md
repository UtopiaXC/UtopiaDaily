# 商店协议

本规范定义第三方 Utopia Daily 扩展商店的索引 JSON 结构、归档包规则、安全校验要求及 GitHub 自动化发布流程。

## `store.json` 索引规范 v1

管理员添加的商店 URL 必须返回符合以下结构的 UTF-8 JSON：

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

### 字段说明

| 字段 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `schema_version` | `int` | 是 | 固定为 `1` |
| `repository` | `object` | 是 | 商店源名称、描述、主页及维护者信息 |
| `items[].id` | `string` | 是 | 单段唯一标识，仅允许 `[a-z0-9_-]`，需与 `manifest.json` 一致 |
| `items[].kind` | `string` | 是 | `scraper`、`push`、`newspaper_theme`、`push_theme` 四选一 |
| `items[].name` | `string` | 是 | 默认显示名称 |
| `items[].name_i18n` | `object` | 否 | 按语言代码提供的本地化名称 |
| `items[].description` | `string` | 否 | 默认简介 |
| `items[].description_i18n` | `object` | 否 | 按语言代码提供的本地化简介 |
| `items[].version` | `string` | 是 | 语义化版本号 |
| `items[].min_core_version` | `string` | 否 | 最低核心版本要求，低于该版本时禁止安装 |
| `items[].author` | `string` | 是 | 作者名 |
| `items[].runtime` | `string` | 否 | 插件运行时：`python`、`node`、`typescript` |
| `items[].has_taxonomy` | `boolean` | 否 | 抓取插件是否内置 `taxonomy` 分类方案 |
| `items[].tags` | `string[]` | 否 | 搜索关键词标签 |
| `items[].download_url` | `string` | 是 | 压缩包直链，支持 HTTP 或 HTTPS，上限 50 MB |
| `items[].sha256` | `string` | 推荐 | 压缩包小写十六进制 SHA-256 摘要 |
| `items[].preview_url` | `string` | 否 | 预览图片公开地址 |

## 归档打包规则

- 支持格式：`.zip`、`.tar.gz`、`.tgz`。
- 目录布局：`manifest.json` 必须位于压缩包根目录或单一顶层目录内。
- 安全限制：拒绝 `../` 路径穿越、绝对路径、符号链接及硬链接；索引文件上限 `4 MB`，压缩包上限 `50 MB`；禁止覆盖内置模块或主题 ID。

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

## 自建 GitHub 商店仓库

推荐仓库目录结构：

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

## GitHub Actions 自动发布示例

推送 `v*` 标签或手动触发时，自动打包所有扩展、计算 SHA-256 并上传至 GitHub Release：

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

发布完成后，可将 `https://github.com/<owner>/<repo>/releases/latest/download/store.json` 填入 Utopia Daily 商店源管理页面直接使用。
