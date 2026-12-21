# Frontend Themes

Utopia Daily separates visual presentation into two theme types: sandboxed newspaper themes for the public web reader `/` and server-rendered Go template themes for push digests.

![Public Newspaper Reader](../../images/newspaper.png)

## Global Reader Settings

Configure reader behavior under `Frontend Config`:

![Frontend Config](../../images/frontend-config.png)

| Setting | Default | Description |
| --- | --- | --- |
| `newspaper_title` | `Utopia Daily` | Masthead title |
| `newspaper_subtitle` | `Daily News Digest` | Masthead subtitle |
| `newspaper_lookback_days` | `3` | Days of recent articles displayed |
| `newspaper_max_items` | `100` | Maximum items shown on the page |
| `newspaper_theme` | `classic` | Default active newspaper theme ID |
| `newspaper_sort` | `newest` | Sorting mode: `newest` or `source` |
| `newspaper_show_tags` | `true` | Show classification tags |
| `newspaper_show_summary` | `false` | Show article summaries |
| `newspaper_show_author` | `true` | Show author or sub-source |
| `newspaper_show_source_filter` | `true` | Show top source filter bar |
| `newspaper_allow_theme_switch` | `true` | Allow visitors to switch themes |
| `newspaper_use_ai_title` | `false` | Prefer AI rewritten titles |
| `newspaper_use_translated_title` | `false` | Prefer translated titles |
| `newspaper_use_ai_summary` | `false` | Prefer AI summaries |
| `newspaper_use_translated_summary` | `false` | Prefer translated summaries |
| `newspaper_collapse_long_content` | `false` | Collapse long article bodies |
| `newspaper_max_content_length` | `200` | Character threshold for collapsing |
| `newspaper_max_image_count` | `3` | Maximum images rendered per article |

Per-source overrides allow customizing lookback days, max items, display toggles, and visible tag filters for individual scrapers.

## Newspaper Themes

| Theme ID | Name | Source | Layout |
| --- | --- | --- | --- |
| `classic` | Classic Newspaper | Built-in | Multi-column broadsheet rendered directly by the host app |
| `modern` | Modern Minimalist | Store | Clean masonry card waterfall |
| `feed` | Timeline Feed | Store | Compact chronological feed |

Modern Minimalist theme preview:

![Modern Minimalist Theme](../../images/newspaper-modern.png)

Timeline Feed theme preview:

![Timeline Feed Theme](../../images/newspaper-feed.png)

External newspaper themes live under `data/themes/newspaper/<id>/` and execute inside `<iframe sandbox="allow-scripts allow-popups">`. They cannot access cookies or auth tokens; all data and controls flow over `postMessage`. See [Theme Specification](/en/development/theme-spec).

## Push Digest Themes

![Push Digest Theme Preview](../../images/push-themes.png)

Push themes live under `data/themes/push/<id>/` and compile HTML, Markdown, and plain text server-side via Go templates.

| Theme ID | Name | Source | Notes |
| --- | --- | --- | --- |
| `push_classic` | Classic Brief | Built-in | Broadsheet email digest with source anchor links |
| `push_modern` | Modern Card Brief | Store | Crisp slate header with card-styled blocks |

Configure theme colors, summary toggles, and footer notes inside `Push Modules`, previewing all three formats live. Optional `compatible_channels` restricts a theme to matching push plugins.
