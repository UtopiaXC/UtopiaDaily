# UtopiaDaily Plugin and Theme Specification

This specification documents how to author multi-runtime plugins (`python`, `node`, `typescript`), sandboxed newspaper frontend themes (`newspaper_theme`), and server-side push digest themes (`push_theme`).

---

## 1. Multi-Runtime Plugins (`scraper` & `push`)

External plugins live under `plugins/scrapers/<id>/` or `plugins/push/<id>/`.

### 1.1 Supported Script Runtimes

| Runtime | `runtime` Value | Dependency File | Execution Behavior |
| :--- | :--- | :--- | :--- |
| Python 3 | `python` | `requirements.txt` or `pyproject.toml` | Isolated `.venv` managed via `uv` or `python -m venv` |
| Node.js | `node` | `package.json` | Isolated `node_modules` installed via `npm ci` or `npm install` |
| TypeScript | `typescript` | `package.json` | Executed via local `tsx` or Node.js 22.6+ native type stripping |

If `runtime` is omitted in `manifest.json`, UtopiaDaily infers it from `entry`, `command`, or dependency files.

### 1.2 Plugin `manifest.json`

```json
{
  "id": "example_ts_scraper",
  "kind": "scraper",
  "runtime": "typescript",
  "entry": "index.ts",
  "version": "1.0.0",
  "author": "Author",
  "configs": [
    {
      "key": "feed_url",
      "type": "string",
      "default_value": "https://example.com/feed.xml",
      "sort_order": 1
    }
  ],
  "tasks": [
    {
      "key": "fetch_latest",
      "default_cron": "0 */2 * * *",
      "default_enabled": false
    }
  ]
}
```

Notes:
- Either `entry` (preferred) or `command` (`["python3", "main.py"]`) may be provided.
- Push plugins (`"kind": "push"`) should omit `tasks`, because push schedules are configured per user task in My Push Settings.
- Supported config field types: `string`, `int`, `bool`, `select`, `password`, `array`.

### 1.2.1 Optional Built-in Classification Taxonomy (`taxonomy`)

Specialized content scrapers (for example anime calendars, video rankings, or curated indie blogs — NOT general news feeds) may embed an optional `"taxonomy"` object inside `manifest.json`. When UtopiaDaily installs or syncs the plugin, it automatically registers a 3-tier `TagProfile` localized by `default_locale` and links it as the module's initial classification strategy while still respecting the active classification engine.

```json
"taxonomy": {
  "name": "Custom Module Taxonomy",
  "name_i18n": {
    "zh_CN": "模块内置分类",
    "en_US": "Custom Module Taxonomy"
  },
  "description": "Tailored 3-tier classification rules for this source",
  "description_i18n": {
    "zh_CN": "针对该信息源定制的三级分类方案",
    "en_US": "Tailored 3-tier classification rules for this source"
  },
  "groups": [
    {
      "name": "Format",
      "name_i18n": { "zh_CN": "内容形态", "en_US": "Format" },
      "selection_mode": "single",
      "max_results": 1,
      "tags": [
        {
          "name": "Review",
          "name_i18n": { "zh_CN": "评测", "en_US": "Review" },
          "priority": 10,
          "keywords": ["review", "benchmark"],
          "keywords_i18n": {
            "zh_CN": ["评测", "体验", "对比"],
            "en_US": ["review", "benchmark", "hands-on"]
          }
        }
      ]
    }
  ]
}
```

### 1.3 Stdio Execution Contract

- **stdin**: One JSON object `{ "task_id": "<task_key>", "config": { ... } }`.
  - Connection test invokes the plugin with `"task_id": "test"`. For push plugins, `"test_recipient"` may be present in `config`.
  - For push delivery, `config` includes:
    - `recipient`: Target address or webhook identifier
    - `title`: Digest title
    - `theme_id`: Selected push theme ID
    - `articles`: Array of article objects (`Title`, `Summary`, `SourceName`, `Author`, `ExternalURL`, `PublishedAt`)
    - `rendered`: Pre-rendered object `{ "subject", "html", "markdown", "text" }` produced by the Push Theme Engine
- **stdout**: One JSON object `{ "status": "success" | "failed", "data": [...], "message": "..." }`.
- **stderr**: Captured to server logs without affecting stdout JSON parsing.

---

## 2. Newspaper Frontend Themes (`newspaper_theme`)

External newspaper themes live under `themes/newspaper/<id>/` and are rendered inside a security-sandboxed `iframe` (`sandbox="allow-scripts allow-popups"`). Authors may use plain HTML/CSS/JS or bundle any frontend framework such as Vue, React, Svelte, or Tailwind into static assets.

### 2.1 Theme `manifest.json`

```json
{
  "id": "editorial_dark",
  "kind": "newspaper_theme",
  "name": "Editorial Dark",
  "description": "High-contrast dark broadsheet layout",
  "version": "1.0.0",
  "author": "Author",
  "entry": "index.html",
  "preview": "preview.png",
  "owns_controls": true,
  "configs": [
    {
      "key": "accent_color",
      "type": "string",
      "default_value": "#38bdf8",
      "sort_order": 1
    },
    {
      "key": "columns",
      "type": "select",
      "default_value": "2",
      "options": ["1", "2", "3"],
      "sort_order": 2
    }
  ]
}
```

### 2.2 Host-to-Sandbox `postMessage` Bridge SDK

Because external themes run inside a sandboxed `iframe`, they cannot access authentication tokens directly. All data and actions flow through `window.parent.postMessage`:

1. **Theme Ready Signal** (`iframe -> host`):
   ```js
   window.parent.postMessage({ type: 'utopia:ready' }, '*')
   ```
2. **Data Initialization & Updates** (`host -> iframe`):
   Listen for `window.addEventListener('message', (e) => ...)` where `e.data.type` is `utopia:init` or `utopia:update`. `e.data.payload` contains:
   - `mastheadTitle`, `mastheadSubtitle`, `footerPublisher`
   - `formattedCurrentDate`, `lastUpdatedText`
   - `news`: Array of articles (`id`, `title`, `summary`, `content`, `content_type`, `render_type`, `source`, `module_id`, `author`, `from_url`, `datetime_released`, `tags`, `attachments`, `quotation`)
   - `groupedNews`: Map of `source -> articles[]`
   - `sources`: Available source filter list
   - `selectedSource`: Currently active source filter
   - `config`: Newspaper display settings (`show_tags`, `show_summary`, `show_author`, `show_source_filter`, `allow_theme_switch`)
   - `themeConfig`: Map of custom values configured by the admin for this theme
   - `themes`, `availableThemes`, `activeTheme`, `dashboardUrl`, `isPreviewMode`, `languages`, `currentLocale`, `messages`, `loading`, `error`
3. **Interactive Commands** (`iframe -> host`):
   - Filter by source: `window.parent.postMessage({ type: 'utopia:select-source', payload: sourceId }, '*')`
   - Change language: `window.parent.postMessage({ type: 'utopia:change-locale', payload: 'zh_CN' }, '*')`
   - Switch theme: `window.parent.postMessage({ type: 'utopia:switch-theme', payload: themeId }, '*')`
   - Open dashboard: `window.parent.postMessage({ type: 'utopia:open-dashboard' }, '*')`
   - Claim top controls ownership (hides host floating dock when `owns_controls` is not set in `manifest.json`): `window.parent.postMessage({ type: 'utopia:controls-mounted', payload: true }, '*')`
   - Retry loading: `window.parent.postMessage({ type: 'utopia:retry' }, '*')`

---

## 3. Push Digest Themes (`push_theme`)

Push themes live under `themes/push/<id>/` and render digests server-side using Go templates so emails and messaging payloads remain portable and safe.

### 3.1 Directory Layout

```text
themes/push/compact_digest/
├── manifest.json
├── template.html
├── template.md
├── template.txt
└── locales/
    ├── en_US.json
    └── zh_CN.json
```

### 3.2 Theme `manifest.json`

```json
{
  "id": "compact_digest",
  "kind": "push_theme",
  "name": "Compact Digest",
  "description": "Minimalist digest layout compatible with email and webhook channels",
  "version": "1.0.0",
  "author": "Author",
  "formats": ["html", "markdown", "text"],
  "compatible_channels": ["smtp_pusher"],
  "configs": [
    {
      "key": "show_summary",
      "type": "bool",
      "default_value": "true",
      "sort_order": 1
    }
  ]
}
```

- Leaving `compatible_channels` empty allows the theme to be used with any push channel.

### 3.3 Template Context & Helper Functions

Available context fields inside `template.html`, `template.md`, and `template.txt`:
- `.SiteName`: Configured site name
- `.DigestTitle`: User task digest title
- `.Subject`: Formatted subject line
- `.GeneratedDate`: `YYYY-MM-DD`
- `.Articles`: Slice of articles (`Title`, `Summary`, `SourceName`, `Author`, `ExternalURL`, `PublishedAt`)
- `.Config`: Map of theme configuration values

Available template helper functions:
- `stripMarkdown <str>`
- `truncate <str> <maxRunes>`
- `upper <str>`
- `add <a> <b>`
