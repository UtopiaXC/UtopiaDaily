# MCP Server

Utopia Daily exposes a built-in Model Context Protocol JSON-RPC 2.0 server over Streamable HTTP. Connect OpenClaw, Claude Desktop, Cursor, or custom AI agents directly to collected articles, AI summaries, translations, tags, and stats.

![MCP Server Config](../../images/mcp-config.png)

## Endpoint

- Protocol version: `2025-03-26`
- Transport: Streamable HTTP
- Endpoint: `POST <base_url>/mcp` (default `http://localhost:5197/mcp`)
- Metadata probe: `GET <base_url>/mcp`

## Global Switches

- `mcp_enabled` (default `true`): Enables or disables the `/mcp` endpoint.
- `mcp_allow_content` (default `true`): Controls whether `get_article_detail` includes full original content.

## Token Authentication

Every `POST /mcp` request requires an active token created under `MCP Services`. Missing or invalid tokens return HTTP `401 Unauthorized`. Pass the token via:

1. `Authorization: Bearer <token>` (recommended)
2. `X-MCP-Token: <token>`
3. Query parameter `?token=<token>`

Tokens can be created, renamed, toggled, or deleted with immediate effect.

## Access Control & Quotas

Tokens inherit the owning user's role permissions and scraper module whitelist:

- `admin` reads all enabled and historical modules.
- Non-admin roles only receive articles from granted modules. Requesting a disallowed article ID returns not-found.

| Quota Field | `admin` Default | Other Roles Default | Exceeded Behavior |
| --- | --- | --- | --- |
| `mcp_rate_limit_rpm` | `0` (unlimited) | `5` req / min | HTTP `429` with `Retry-After` header |
| `mcp_max_results` | `1000` | `50` | HTTP `429` when requested `limit` exceeds max |

## Available Tools

### `search_news`

Search articles by keywords, source module ID or name, classification tag, and lookback window.

Arguments: `query`, `source`, `tag`, `hours`, `days`, `limit` (all optional).

### `get_latest_news`

Fetch recently released items (defaults to 24 hours).

Arguments: `hours` (default `24`), `source`, `tag`, `limit`.

### `get_article_detail`

Retrieve metadata, AI title/summary, translations, quotations, tags, and original content when `mcp_allow_content` is enabled.

Arguments: `id` (integer, required).

### `list_news_sources`

List scraper modules and active sources permitted for the token's role. No arguments.

### `list_news_tags`

List configured tag profiles, groups, and tag names. No arguments.

### `get_daily_digest`

Return a structured digest for a calendar date (`YYYY-MM-DD`, defaults to today).

Arguments: `date`, `source`, `limit`.

### `get_news_stats`

Return article counts grouped by permitted source module and top tags.

Arguments: `hours` (default `24`).

### `get_articles_by_tag`

Fetch articles matching a specific classification tag across permitted sources.

Arguments: `tag` (string, required), `hours`, `days`, `limit`.

## Client Configuration

### Streamable HTTP Clients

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

### curl Verification

List tools:

```bash
curl -X POST http://localhost:5197/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_MCP_TOKEN" \
  -d '{
    "jsonrpc": "2.0",
    "id": 1,
    "method": "tools/list"
  }'
```

Initialize session:

```bash
curl -X POST http://localhost:5197/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_MCP_TOKEN" \
  -d '{
    "jsonrpc": "2.0",
    "id": 2,
    "method": "initialize",
    "params": {
      "protocolVersion": "2025-03-26",
      "capabilities": {},
      "clientInfo": {
        "name": "cli-test",
        "version": "1.0.0"
      }
    }
  }'
```

Call `search_news`:

```bash
curl -X POST http://localhost:5197/mcp \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_MCP_TOKEN" \
  -d '{
    "jsonrpc": "2.0",
    "id": 3,
    "method": "tools/call",
    "params": {
      "name": "search_news",
      "arguments": {
        "query": "AI",
        "hours": 24,
        "limit": 10
      }
    }
  }'
```

Example JSON-RPC response:

```json
{
  "jsonrpc": "2.0",
  "id": 3,
  "result": {
    "content": [
      {
        "type": "text",
        "text": "{\"count\":1,\"items\":[{\"id\":42,\"title\":\"Example AI News\",\"source\":\"ITHome\",\"tags\":[\"AI\"]}]}"
      }
    ]
  }
}
```
