# MCP 服务

Utopia Daily 内置符合 Model Context Protocol 标准的 JSON-RPC 2.0 服务端，采用 Streamable HTTP 传输协议。你可以将 OpenClaw、Claude Desktop、Cursor 或自建 Agent 直接接入平台，实时查询已抓取的文章、摘要、译文、标签及统计数据。

![MCP 服务配置](../images/mcp-config.png)

## 协议端点

- 协议版本：`2025-03-26`
- 传输方式：Streamable HTTP
- 调用地址：`POST <base_url>/mcp`，默认 `http://localhost:5197/mcp`
- 元信息探测：`GET <base_url>/mcp`

## 全局开关

在管理后台 `MCP 服务` 页面或系统配置中提供两个全局开关：

- `mcp_enabled`：默认 `true`，控制是否对外启用 `/mcp` 接口。
- `mcp_allow_content`：默认 `true`，控制 `get_article_detail` 是否返回文章原文正文。

## 令牌鉴权

所有 `POST /mcp` 请求必须携带在 `MCP 服务` 页面创建的有效访问令牌。未认证请求将返回 HTTP `401 Unauthorized`。支持以下三种传递方式，推荐使用请求头：

1. `Authorization: Bearer <token>`
2. `X-MCP-Token: <token>`
3. URL 查询参数 `?token=<token>`

令牌支持创建、重命名、启用停用及删除。停用或删除后立即失效。

## 权限隔离及配额限制

每个 MCP 令牌继承其所属用户的角色权限及抓取模块白名单：

- `admin` 角色可查询全部已启用及历史抓取模块的文章。
- 非 `admin` 角色只能获取授权给该角色的抓取模块数据。请求未授权文章 ID 时直接返回未找到错误。

配额由所属角色的以下两个字段控制，在 `用户管理 -> 角色` 中调整：

| 配额字段 | `admin` 默认值 | 其他角色默认值 | 超限行为 |
| --- | --- | --- | --- |
| `mcp_rate_limit_rpm` | `0`，不限制 | `5` 次每分钟 | 返回 HTTP `429` 及 `Retry-After` 响应头 |
| `mcp_max_results` | `1000` 条 | `50` 条 | 请求 `limit` 超出上限时返回 HTTP `429` |

## 可用工具清单

### `search_news`

按关键词、信息源、分类标签及时间范围检索文章。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `query` | `string` | 否 | 在标题、摘要、正文及来源中执行关键词匹配 |
| `source` | `string` | 否 | 抓取模块 ID 或部分来源名称 |
| `tag` | `string` | 否 | 分类标签名称 |
| `hours` | `integer` | 否 | 回溯最近 N 小时 |
| `days` | `integer` | 否 | 未提供 `hours` 时生效，回溯最近 N 天 |
| `limit` | `integer` | 否 | 最大返回条数，不得超过角色 `mcp_max_results` |

### `get_latest_news`

获取近期发布的新闻条目，默认回溯 24 小时。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `hours` | `integer` | 否 | 回溯小时数，默认 `24` |
| `source` | `string` | 否 | 抓取模块 ID 或来源名称 |
| `tag` | `string` | 否 | 分类标签名称 |
| `limit` | `integer` | 否 | 最大返回条数 |

### `get_article_detail`

按数字文章 ID 获取完整元数据、AI 标题、AI 摘要、翻译结果、引用及标签。仅在 `mcp_allow_content` 开启时返回原文正文。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `id` | `integer` | 是 | 文章数字 ID |

### `list_news_sources`

列出当前令牌所属角色允许访问的抓取模块及活跃信息源。无参数。

### `list_news_tags`

列出已配置的标签方案、标签组及具体标签名称。无参数。

### `get_daily_digest`

获取指定自然日的结构化新闻日报，包含可用 AI 标题、AI 摘要、译文及标签。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `date` | `string` | 否 | 目标日期，格式 `YYYY-MM-DD`，默认当天 |
| `source` | `string` | 否 | 可选模块 ID 或来源名称筛选 |
| `limit` | `integer` | 否 | 最大返回条数 |

### `get_news_stats`

统计时间窗口内各允许访问模块的文章数量及高频分类标签。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `hours` | `integer` | 否 | 回溯小时数，默认 `24` |

### `get_articles_by_tag`

按指定分类标签获取允许访问模块下的文章。

| 参数 | 类型 | 必填 | 说明 |
| --- | --- | --- | --- |
| `tag` | `string` | 是 | 分类标签名称 |
| `hours` | `integer` | 否 | 回溯小时数 |
| `days` | `integer` | 否 | 回溯天数 |
| `limit` | `integer` | 否 | 最大返回条数 |

## 客户端配置示例

### OpenClaw 及 Streamable HTTP 客户端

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

### curl 调试示例

列出全部可用工具：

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

调用 `initialize` 握手：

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

调用 `search_news` 检索最近 24 小时内的科技新闻：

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

返回结果遵循标准 JSON-RPC 2.0 响应结构：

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
