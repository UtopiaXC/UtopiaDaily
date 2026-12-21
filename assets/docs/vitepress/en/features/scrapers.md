# Scraper Engine

The Utopia Daily core contains zero site-specific crawlers. Every news source lives as an isolated plugin under `data/plugins/scrapers/<id>/`, installed from the Extension Store or placed manually and reloaded.

![Scraper Modules](../../images/scraper-modules.png)

## Multi-Runtime Support

The runner executes plugins across three script runtimes over a stdio JSON contract:

| Runtime | `runtime` Value | Dependency File | Isolation |
| --- | --- | --- | --- |
| Python 3 | `python` | `requirements.txt` or `pyproject.toml` | Isolated `.venv` via `uv` or `python -m venv` |
| Node.js | `node` | `package.json` | Isolated `node_modules` via `npm ci` or `npm install` |
| TypeScript | `typescript` | `package.json` | Local `tsx` or Node.js 22.6+ native type stripping |

Clicking **Prepare Environment** installs dependencies into the plugin's isolated directory.

## Module Controls

![Scraper Module Detail](../../images/scraper-detail.png)

Inside `Scraper Modules`, administrators can:

- Enable or disable modules without deleting historical articles.
- Prepare isolated runtime environments.
- Edit dynamic config forms generated from `manifest.json`, supporting strings, integers, booleans, selects, multi-selects, passwords, arrays, conditional visibility, and nested sub-fields.
- Use plugin-declared UI slots for custom buttons, QR login modals, dynamic autocomplete, and sandboxed HTML panels.
- Override proxy node and task timeout per module.
- Test connectivity using `task_id: "test"`.
- Run any declared task manually.
- Manage the role access whitelist controlling visibility in personal push subscriptions and MCP.

## Official Store Scrapers

The official store currently publishes 12 scrapers:

| Module ID | Name | Runtime | Bundled Taxonomy | Summary |
| --- | --- | --- | --- | --- |
| `bangumi_anime` | Bangumi Anime Tracker | `python` | Yes | Daily airing schedules and personal watching list updates |
| `bilibili_ranking_and_update` | Bilibili Ranking & Updates | `python` | Yes | Trending rankings and tracked creator uploads |
| `foreverblog` | ForeverBlog Chinese Indie Blogs | `typescript` | Yes | Latest posts from ForeverBlog indie sites |
| `github_trending` | GitHub Open Source Trending | `python` | No | Trending repositories via official GitHub Search API |
| `hackernews` | Hacker News | `node` | No | Top tech and startup stories via official HN API |
| `ithome` | ITHome Tech News | `node` | No | Hardware, consumer tech, and AI flashes from ITHome RSS |
| `oschina_news` | OSChina News | `python` | No | Open-source releases and developer news from OSCHINA RSS |
| `rss_feed` | Universal RSS & Atom Feed | `python` | No | Subscribe to any public RSS 2.0, Atom 1.0, or RDF XML feed |
| `ruanyifeng_weekly` | Ruanyifeng Weekly & Blog | `python` | Yes | Weekly digest and essays from Ruanyifeng's Atom feed |
| `sspai` | Sspai Featured | `typescript` | Yes | Productivity and tech essays from Sspai RSS |
| `telegram_channel` | Telegram Public Channel | `python` | No | Messages from public Telegram channel web views |
| `v2ex_hot` | V2EX Community Hot | `python` | No | Trending tech topics from V2EX public JSON API |

## Bundled Taxonomies

Specialized scrapers may embed a `taxonomy` block inside `manifest.json`. Installing or syncing the plugin registers a localized 3-tier `TagProfile` and assigns it as the module's initial classification strategy while remaining fully editable in the dashboard.
