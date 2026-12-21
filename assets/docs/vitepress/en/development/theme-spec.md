# Theme Specification

Utopia Daily supports two theme formats: sandboxed `iframe` frontend themes (`newspaper_theme`) and server-rendered Go template push themes (`push_theme`).

## Newspaper Frontend Themes (`newspaper_theme`)

Place external themes under `data/themes/newspaper/<id>/`:

```text
data/themes/newspaper/editorial_dark/
├── manifest.json
├── index.html
├── app.js
├── style.css
└── preview.png
```

### `manifest.json`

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

### `postMessage` Bridge SDK

Because themes run inside a sandboxed iframe, all data and controls flow through `window.parent.postMessage`:

1. Theme ready signal: `{ type: 'utopia:ready' }`
2. Host initialization and updates: `utopia:init` or `utopia:update` with payload fields `mastheadTitle`, `mastheadSubtitle`, `footerPublisher`, `formattedCurrentDate`, `lastUpdatedText`, `news`, `groupedNews`, `sources`, `sourceFilters`, `selectedSource`, `authors`, `selectedAuthor`, `config`, `themeConfig`, `themes`, `availableThemes`, `activeTheme`, `dashboardUrl`, `isPreviewMode`, `languages`, `currentLocale`, `messages`, `loading`, and `error`.
3. Commands from theme to host:
   - `{ type: 'utopia:select-source', payload: sourceId }`
   - `{ type: 'utopia:select-author', payload: authorName }`
   - `{ type: 'utopia:change-locale', payload: 'en_US' }`
   - `{ type: 'utopia:switch-theme', payload: themeId }`
   - `{ type: 'utopia:open-dashboard' }`
   - `{ type: 'utopia:controls-mounted', payload: true }`
   - `{ type: 'utopia:retry' }`

### Complete Minimal Theme Example

`index.html`:

```html
<!doctype html>
<html lang="en">
<head>
  <meta charset="UTF-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <title>Editorial Dark</title>
  <link rel="stylesheet" href="style.css" />
</head>
<body>
  <header class="masthead">
    <h1 id="title">Utopia Daily</h1>
    <p id="subtitle"></p>
    <div id="filters" class="filters"></div>
  </header>
  <main id="grid" class="grid"></main>
  <script src="app.js"></script>
</body>
</html>
```

`style.css`:

```css
* {
  box-sizing: border-box;
}

body {
  margin: 0;
  padding: 32px;
  font-family: system-ui, -apple-system, sans-serif;
  background: #0f172a;
  color: #e2e8f0;
}

.masthead {
  border-bottom: 1px solid #334155;
  padding-bottom: 16px;
  margin-bottom: 24px;
}

.masthead h1 {
  margin: 0 0 8px;
  font-size: 2rem;
}

.masthead p {
  margin: 0 0 12px;
  color: #94a3b8;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.filter-btn {
  padding: 6px 12px;
  border-radius: 6px;
  border: 1px solid #475569;
  background: transparent;
  color: #e2e8f0;
  cursor: pointer;
}

.filter-btn.active {
  border-color: var(--accent, #38bdf8);
  color: var(--accent, #38bdf8);
}

.grid {
  display: grid;
  gap: 16px;
  grid-template-columns: repeat(var(--cols, 2), minmax(0, 1fr));
}

.card {
  padding: 16px;
  border-radius: 8px;
  background: #1e293b;
  border: 1px solid #334155;
}

.card a {
  color: var(--accent, #38bdf8);
  text-decoration: none;
  font-weight: 600;
}

.meta {
  font-size: 12px;
  color: #94a3b8;
  margin: 8px 0;
}
```

`app.js`:

```javascript
function escapeHtml(str) {
  return String(str || "")
    .replace(/&/g, "&amp;")
    .replace(/</g, "&lt;")
    .replace(/>/g, "&gt;")
    .replace(/"/g, "&quot;");
}

function render(payload) {
  const accent = payload.themeConfig?.accent_color || "#38bdf8";
  const cols = payload.themeConfig?.columns || "2";
  document.documentElement.style.setProperty("--accent", accent);
  document.documentElement.style.setProperty("--cols", cols);

  document.getElementById("title").textContent = payload.mastheadTitle || "Utopia Daily";
  document.getElementById("subtitle").textContent = payload.mastheadSubtitle || "";

  const filters = document.getElementById("filters");
  const list = payload.sourceFilters || [];
  filters.innerHTML = "";
  const allBtn = document.createElement("button");
  allBtn.className = "filter-btn" + (!payload.selectedSource ? " active" : "");
  allBtn.textContent = "All";
  allBtn.onclick = () => window.parent.postMessage({ type: "utopia:select-source", payload: "" }, "*");
  filters.appendChild(allBtn);

  for (const src of list) {
    const btn = document.createElement("button");
    btn.className = "filter-btn" + (payload.selectedSource === src.id ? " active" : "");
    btn.textContent = src.label;
    btn.onclick = () => window.parent.postMessage({ type: "utopia:select-source", payload: src.id }, "*");
    filters.appendChild(btn);
  }

  const grid = document.getElementById("grid");
  const articles = payload.news || [];
  grid.innerHTML = articles
    .map(
      (item) => `
      <article class="card">
        <a href="${escapeHtml(item.from_url)}" target="_blank" rel="noopener noreferrer">
          ${escapeHtml(item.title)}
        </a>
        <div class="meta">${escapeHtml(item.source)} · ${escapeHtml(item.datetime_released || "")}</div>
        <p>${escapeHtml(item.summary || "")}</p>
      </article>`
    )
    .join("");
}

window.addEventListener("message", (event) => {
  const msg = event.data;
  if (!msg || typeof msg !== "object") return;
  if (msg.type === "utopia:init" || msg.type === "utopia:update") {
    render(msg.payload || {});
  }
});

window.parent.postMessage({ type: "utopia:ready" }, "*");
```

## Push Digest Themes (`push_theme`)

Place external push themes under `data/themes/push/<id>/`:

```text
data/themes/push/compact_digest/
├── manifest.json
├── template.html
├── template.md
├── template.txt
└── locales/
    ├── en_US.json
    └── zh_CN.json
```

### `manifest.json`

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

Leaving `compatible_channels` empty allows use with any push channel.

### Context Fields & Helpers

Available root fields: `.SiteName`, `.DigestTitle`, `.Subject`, `.GeneratedDate`, `.Articles`, `.SourceGroups`, `.Config`.

Available helper functions: `stripMarkdown`, `truncate`, `upper`, `add`, `dict`.

### Complete Template Examples

`template.html`:

```html
<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8" />
  <title>{{.Subject}}</title>
</head>
<body style="margin:0;padding:24px;background:#f8fafc;font-family:Arial,sans-serif;color:#0f172a;">
  <div style="max-width:640px;margin:0 auto;background:#ffffff;border:1px solid #e2e8f0;border-radius:8px;overflow:hidden;">
    <div style="padding:20px 24px;background:#0f172a;color:#ffffff;">
      <div style="font-size:11px;opacity:0.75;text-transform:uppercase;">{{.SiteName}} · {{.GeneratedDate}}</div>
      <h1 style="margin:6px 0 0;font-size:20px;">{{.DigestTitle}}</h1>
    </div>
    <div style="padding:20px 24px;">
      {{if eq (len .Articles) 0}}
        <p style="color:#64748b;">No articles in this period.</p>
      {{else}}
        {{range $i, $art := .Articles}}
          <div style="padding:12px 0;border-bottom:1px solid #e2e8f0;">
            <div style="font-weight:600;font-size:15px;">
              {{add $i 1}}.
              {{if $art.ExternalURL}}
                <a href="{{$art.ExternalURL}}" style="color:#0f766e;text-decoration:none;">{{stripMarkdown $art.Title}}</a>
              {{else}}
                {{stripMarkdown $art.Title}}
              {{end}}
            </div>
            <div style="font-size:12px;color:#64748b;margin-top:4px;">
              {{$art.SourceName}}{{if $art.Author}} · {{$art.Author}}{{end}}
            </div>
            {{if and (index $.Config "show_summary") $art.Summary}}
              <p style="font-size:13px;color:#334155;margin:6px 0 0;">{{truncate (stripMarkdown $art.Summary) 200}}</p>
            {{end}}
          </div>
        {{end}}
      {{end}}
    </div>
  </div>
</body>
</html>
```

`template.md`:

```markdown
# {{.DigestTitle}}

> {{.SiteName}} · {{.GeneratedDate}}

{{range $i, $art := .Articles}}{{add $i 1}}. **[{{stripMarkdown $art.Title}}]({{$art.ExternalURL}})** — {{$art.SourceName}}
{{if and (index $.Config "show_summary") $art.Summary}}> {{truncate (stripMarkdown $art.Summary) 180}}
{{end}}
{{end}}
```

`template.txt`:

```text
{{upper .SiteName}} - {{.DigestTitle}} ({{.GeneratedDate}})
==================================================
{{range $i, $art := .Articles}}
{{add $i 1}}. {{stripMarkdown $art.Title}} [{{$art.SourceName}}]
   {{$art.ExternalURL}}
{{if and (index $.Config "show_summary") $art.Summary}}   {{truncate (stripMarkdown $art.Summary) 160}}
{{end}}{{end}}
```
