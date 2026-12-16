# UtopiaDaily MCP Server Integration Guide

UtopiaDaily exposes a built-in **Model Context Protocol (MCP)** JSON-RPC 2.0 server over Streamable HTTP so AI assistants such as **OpenClaw**, **Claude Desktop**, **Cursor**, or custom MCP clients can directly query collected news, summaries, translations, digests, tags, and library statistics.

---

## 1. Endpoint & Transport

- **Protocol Version**: `2025-03-26`
- **Transport**: Streamable HTTP (`POST /mcp`, metadata probe at `GET /mcp`)
- **Full Endpoint URL**: `<base_url>/mcp` (default `http://localhost:5197/mcp`)

---

## 2. Authentication & Role-Based Quotas

Every `POST /mcp` request **must** authenticate with an active MCP Access Token created in **Dashboard -> MCP Services**. Unauthenticated access is rejected with HTTP `401 Unauthorized`.

Supply the token using any of the following methods (Bearer header recommended):

1. `Authorization: Bearer <token>`
2. `X-MCP-Token: <token>`
3. Query parameter: `?token=<token>`

### Permissions & Source Module Whitelist

Each MCP token inherits the owning user's **Role** permissions and **Scraper Module Whitelist**:

- `admin` role has access to all enabled and historical scraper modules.
- Non-admin roles only receive articles, counts, and sources from scraper modules explicitly granted to their role.
- Requests for an article belonging to a disallowed module return a not-found error without leaking data.

### Role Quotas & HTTP `429` Enforcement

Rate limits and maximum items returned per query are configured per Role under **Dashboard -> Users & Roles**:

| Quota Field | `admin` Default | Other Roles Default | Exceeded Behavior |
| :--- | :--- | :--- | :--- |
| `mcp_rate_limit_rpm` | `0` (Unlimited) | `5` requests / minute | HTTP `429` with `Retry-After` header |
| `mcp_max_results` | `1000` items | `50` items | HTTP `429` when requested `limit` exceeds role maximum |

---

## 3. Available MCP Tools

### `search_news`
Search stored news articles by keywords, source module ID or partial source display name, classification tag, and lookback window.

- Arguments:
  - `query` (string, optional): Keyword match across title, summary, content, and source.
  - `source` (string, optional): Scraper module ID or partial source name (e.g. `bangumi_daily`).
  - `tag` (string, optional): Classification tag name filter.
  - `hours` (integer, optional): Look back N hours from now.
  - `days` (integer, optional): Look back N days from now when `hours` is omitted.
  - `limit` (integer, optional): Maximum items to return (must not exceed role `mcp_max_results`).

### `get_latest_news`
Fetch recently released news items (defaults to a 24-hour lookback window).

- Arguments: `hours` (integer, default `24`), `source` (string), `tag` (string), `limit` (integer).

### `get_article_detail`
Retrieve full metadata, original content (when `mcp_allow_content` is enabled), quotations, AI title/summary, translations, and tags for a specific numeric article ID.

- Arguments:
  - `id` (integer, **required**): Numeric article ID.

### `list_news_sources`
List scraper modules and active sources permitted for the token's role.

- Arguments: none.

### `list_news_tags`
List configured classification tag profiles, groups, and tag names.

- Arguments: none.

### `get_daily_digest`
Retrieve a structured daily news digest for a calendar date across permitted sources, including AI titles, AI summaries, translations, and tags when available.

- Arguments:
  - `date` (string, optional): Target calendar date in `YYYY-MM-DD` format (defaults to today).
  - `source` (string, optional): Optional module ID or partial source name filter.
  - `limit` (integer, optional): Maximum items to return (must not exceed role `mcp_max_results`).

### `get_news_stats`
Return article counts grouped by permitted source module and top classification tags within a time window.

- Arguments:
  - `hours` (integer, optional): Lookback window in hours (defaults to `24`).

### `get_articles_by_tag`
Fetch articles tagged with a specific classification tag across permitted sources.

- Arguments:
  - `tag` (string, **required**): Classification tag name.
  - `hours` (integer, optional): Lookback window in hours.
  - `days` (integer, optional): Lookback window in days.
  - `limit` (integer, optional): Maximum items to return (must not exceed role `mcp_max_results`).

---

## 4. Client Configuration Examples

### OpenClaw / Streamable HTTP Client

```json
{
  "mcpServers": {
    "utopia-daily": {
      "transport": "streamable-http",
      "url": "http://localhost:5197/mcp",
      "headers": {
        "Authorization": "Bearer YOUR_MCP_TOKEN"
      }
    }
  }
}
```

### Verification via `curl`

```bash
curl -X POST http://localhost:5197/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_MCP_TOKEN" \
  -d '{"jsonrpc":"2.0","id":1,"method":"tools/list"}'
```
