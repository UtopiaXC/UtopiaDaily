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
- Supported config field types: `string`, `int`, `bool`, `select`, `multiselect`, `password`, `array`.
- Multi-select (`type: "multiselect"`) uses `options` (`[]string`) and `default_items` (`[]string`), storing selected items as a string slice and optionally reading localized labels from `module.<id>.config.<field_key>.option.<option_value>`.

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

### 1.2.2 UI Slots, Buttons, Modals & Custom Sandboxed Widgets (`slots` & Field Extensions)

Plugins (`scraper` and `push`) are completely decoupled from Core UI. Instead of Core special-casing specific plugins, plugins declare custom buttons, QR login modals, interactive field helpers, or embedded HTML/JS panels inside named host **slots** in `manifest.json`:

1. **Module-level `slots` (or `actions`)**:
   ```json
   "slots": [
     {
       "key": "qr_login",
       "slot": "header",
       "type": "button",
       "icon": "qr_code_2",
       "variant": "accent",
       "action": "qr_login",
       "result_mode": "qrcode",
       "poll_action": "qr_poll"
     },
     {
       "key": "status_banner",
       "slot": "config_top",
       "type": "ui",
       "ui_entry": "ui/panel.html",
       "height": "180px"
     }
   ]
   ```
   - `slot`: Host mount location — `header` (default), `config_toolbar`, `config_top`, `config_bottom`, `detail_top`, `detail_bottom`, or `none` (hidden RPC action callable only by custom UI widgets).
   - `type`: `button` (default) renders a themed Core button invoking `action` (defaults to `key`); `ui` mounts a sandboxed `<iframe sandbox="allow-scripts allow-popups">` pointing to `ui_entry` under the plugin's `ui/` directory.
   - `variant`: Optional button style (`default`, `primary`, `accent`, `danger`).
   - `result_mode`: How Core interprets action output:
     - `toast` (default): Shows notification from `data.message` / `message`.
     - `qrcode`: Opens a Core QR modal rendering `data.url`, polls `poll_action` every 2s with `{ "qrcode_key": data.qrcode_key }`, recognizes `status` values `"waiting"`, `"scanned"`, `"expired"`, `"confirmed"`, and automatically saves any returned `config_patch`.
     - `modal`: Opens a Core result modal displaying `title`, `desc`, `message`, optional `details` (`[{ "label", "value" }]`), and optional `url` / `link_label`.
     - `custom_ui`: Opens a modal containing the sandboxed `iframe` at `ui_entry`.
     - `merge_array`: Merges unique entries from `data.items` into `target_field` (aware of `display_separator`).
     - `patch_config`: Applies `data.config_patch` directly into the plugin configuration form.

2. **Config Field Extensions (`configs[]`)**:
   - `display_separator` (e.g. `"|"`): Splits `array` item strings `<raw>|<label>` into a human-friendly badge showing `<label> (<raw>)`.
   - `resolve_action`: Invokes `action:<resolve_action>` with `{ "value": "<input>", "field": "<key>" }` when adding an `array` item (or resolving unlabelled items), using returned `data.item` (or `<raw><sep><name>`).
   - `suggestions`: Static array of autocomplete option strings (or `{ "value", "label", "description" }`) displayed on focus/input for `string` and `array` inputs.
   - `suggest_action`: Dynamic module action invoked on input focus with `{ "field_key": "<key>", "query": "<text>" }`, returning `{ "status": "ok", "data": { "suggestions": [...] } }`.
   - `visible_when`: Conditional visibility rule `{ "field", "operator", "value", "values", "all", "any" }` supporting operators `equals` (default), `not_equals`, `in`, `not_in`, `contains`, `not_contains`, `empty`, and `not_empty`.
   - `item_configs`: Array of nested `ConfigFieldSpec` sub-fields configurable independently for every active `select`, `multiselect`, or `array` item.
   - `option_configs`: Map of `<option_value> -> ConfigFieldSpec[]` defining option-specific sub-fields that expand below matching selections. Per-option sub-settings are stored as `<field_key>__options` and passed to plugins in `config["<field_key>__options"]` (e.g. `{ "optA": { "subKey": "val" } }`).
   - `actions`: Array of inline field slot buttons rendered next to an `array` input (`key`, `icon`, `variant`, `result_mode`, `target_field`, `poll_action`, `ui_entry`).

3. **Slot & Sub-Field Localization (`locales/*.json`)**:
   - Module slots: `module.<id>.slot.<slot_key>.label` (or `.action.<key>.label`), plus optional `.title`, `.desc`, `.refresh` for modals.
   - Field actions: `module.<id>.config.<field_key>.action.<action_key>.label`.
   - Multi-select/select option labels: `module.<id>.config.<field_key>.option.<value>`.
   - Nested linked sub-fields (`item_configs` / `option_configs`): `module.<id>.config.<field_key>.sub.<sub_key>.desc` and `.hint`.

4. **Sandboxed Custom UI Slot Bridge (`ui/` + `postMessage`)**:
   Static assets placed under `<plugin_dir>/ui/` are served read-only at `/plugins/<kind>/<id>/ui/<file>` inside `<iframe sandbox="allow-scripts allow-popups">` (no direct access to tokens, cookies, or admin endpoints):
   - **Widget -> Host**:
     - `{ type: 'utopia:slot-ready' }`
     - `{ type: 'utopia:slot-resize', payload: { height: 240 } }` (60–900px)
     - `{ type: 'utopia:slot-action', payload: { requestId: '1', action: '<key>', payload: {...} } }` -> invokes declared action and returns `{ type: 'utopia:slot-action-result', payload: { requestId, ok, data, error } }`
     - `{ type: 'utopia:slot-patch-config', payload: { patch: { key: value } } }`
     - `{ type: 'utopia:slot-toast', payload: { message: '...', level: 'success' | 'warning' | 'error' } }`
     - `{ type: 'utopia:slot-close' }`
   - **Host -> Widget**:
     - `{ type: 'utopia:slot-init', payload: { moduleId, kind, slotKey, config, locale, darkMode } }` (secret config values are excluded)

### 1.3 Stdio Execution Contract

- **stdin**: One JSON object `{ "task_id": "<task_key>", "config": { ... }, "payload": { ... }, "context": { "timezone": "Asia/Tokyo", "utc_offset_seconds": 32400, "now_iso": "..." } }`.
  - `context` supplies generic runtime metadata injected by Core without coupling plugins to Core internals (and subprocess environment variables `TZ`, `UTOPIA_TIMEZONE`, `UTOPIA_UTC_OFFSET_SECONDS`, and `UTOPIA_TASK_TIMEOUT` are also populated).
  - Connection test invokes the plugin with `"task_id": "test"`. For push plugins, `"test_recipient"` may be present in `config`.
  - Interactive UI slot actions invoke the plugin with `"task_id": "action:<action_key>"` and action parameters in `"payload"`. Core merges non-secret/unsaved form values with stored database config (including existing secrets) before launching the plugin.
  - When `suggest_action` is invoked, `payload` contains `{ "field_key": "<key>", "query": "<text>" }` and stdout `data.suggestions` returns candidate strings or `{ "value", "label", "description" }` entries.
  - Action responses may return `{ "status": "ok", "data": { ... }, "message": "..." }`; if `data.config_patch` is present, Core persists it to `module_configs` and masks any secret fields before returning to the frontend.
  - For push delivery, `config` includes:
    - `recipient`: Target address or webhook identifier
    - `title`: Digest title
    - `theme_id`: Selected push theme ID
    - `articles`: Array of article objects (`Title`, `Summary`, `SourceName`, `Author`, `ExternalURL`, `PublishedAt`)
    - `rendered`: Pre-rendered object `{ "subject", "html", "markdown", "text" }` produced by the Push Theme Engine
- **stdout**: One JSON object `{ "status": "success" | "ok" | "failed", "data": ..., "message": "..." }`.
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
   - `news`: Array of articles (`id`, `title`, `summary`, `content`, `content_type`, `render_type`, `source`, `module_id`, `module_name`, `author`, `from_url`, `datetime_released`, `tags`, `attachments`, `quotation`, `collapse_long_content`, `max_content_length`, `max_image_count`)
   - `groupedNews`: Map of `source -> articles[]`
   - `sources`: Available source filter label list (compat fallback)
   - `sourceFilters`: Structured top-level source filter list (`[{ id, label }]`)
   - `selectedSource`: Currently active source filter
   - `authors`: Distinct secondary author/sub-source filter list when a specific source has multiple authors (`string[]`)
   - `selectedAuthor`: Currently active secondary author filter
   - `config`: Newspaper display settings (`show_tags`, `show_summary`, `show_author`, `show_source_filter`, `allow_theme_switch`, `collapse_long_content`, `max_content_length`, `max_image_count`)
   - `themeConfig`: Map of custom values configured by the admin for this theme
   - `themes`, `availableThemes`, `activeTheme`, `dashboardUrl`, `isPreviewMode`, `languages`, `currentLocale`, `messages`, `loading`, `error`
3. **Interactive Commands** (`iframe -> host`):
   - Filter by source: `window.parent.postMessage({ type: 'utopia:select-source', payload: sourceId }, '*')`
   - Filter by secondary author: `window.parent.postMessage({ type: 'utopia:select-author', payload: authorName }, '*')`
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
- `.Articles`: Slice of articles (`Title`, `Summary`, `Content`, `SourceName`, `Author`, `ExternalURL`, `PublishedAt`, `BodyCollapsed`, `CollapsedPreview`, `ImageCount`)
- `.SourceGroups`: Slice of source groups (`Anchor`, `Name`, `Count`, `Articles`) for HTML source navigation
- `.Config`: Map of theme configuration values

Available template helper functions:
- `stripMarkdown <str>`
- `truncate <str> <maxRunes>`
- `upper <str>`
- `add <a> <b>`
- `dict <k1> <v1> ...`
