# Roles & Permissions

Utopia Daily enforces Role-Based Access Control across dashboard APIs, scraper source access, and MCP rate quotas. Every user belongs to exactly one role.

![Users and Roles](../../images/users-roles.png)

## Built-in Roles

Three system roles are seeded during initialization. They cannot be deleted, and `admin` always retains every permission.

| Role | System Built-in | Default MCP RPM | Default MCP Max Results | Default Permissions |
| --- | --- | --- | --- | --- |
| `admin` | Yes | `0` for unlimited | `1000` | All 23 permissions and all scraper modules |
| `user` | Yes | `5` per minute | `50` | `user_push.settings`, `newspaper.view` |
| `guest` | Yes | `5` per minute | `50` | `newspaper.view` |

Custom roles can be created under `Users & Roles -> Roles`. A custom role cannot be deleted while users are still assigned to it.

## Permission Codes

| Group | Code | Scope |
| --- | --- | --- |
| `system` | `system.status.view` | View overview metrics, system events, and update checks |
| `system` | `system.config.view` | View system settings and proxy pool |
| `system` | `system.config.edit` | Modify system settings, test SMTP, manage proxies |
| `user_manager` | `user_manager.view` | List users, roles, and permissions |
| `user_manager` | `user_manager.edit` | Create or edit users, reset passwords, ban, unfreeze, manage roles |
| `schedule` | `schedule.view` | View scheduled jobs and run history |
| `schedule` | `schedule.edit` | Edit cron expressions, batch update, trigger manual runs |
| `scraper` | `scraper.view` | List scraper modules, inspect details and access rules |
| `scraper` | `scraper.edit` | Toggle modules, prepare runtimes, edit config, proxy, timeout, run tasks |
| `push_module` | `push_module.view` | View push modules, logs, push themes, and previews |
| `push_module` | `push_module.edit` | Toggle push modules, prepare runtimes, manage themes, run tests |
| `frontend` | `frontend.config.view` | View newspaper settings, source display rules, and frontend themes |
| `frontend` | `frontend.config.edit` | Update frontend settings and manage newspaper themes |
| `user_push` | `user_push.settings` | Manage personal push subscriptions and send test deliveries |
| `newspaper` | `newspaper.view` | Read the public newspaper frontend |
| `data` | `data.view` | Browse articles, details, and tags |
| `data` | `data.edit` | Delete articles, add or remove tags, trigger reclassification |
| `classification` | `classification.view` | View classifier settings, tag profiles, queue, and LLM profiles |
| `classification` | `classification.edit` | Manage ONNX models, Ollama pulls, LLM profiles, taxonomy, and queue |
| `store` | `store.view` | View store repositories, catalog, updates, and installations |
| `store` | `store.manage` | Manage store sources, refresh indexes, install or uninstall extensions |
| `mcp` | `mcp.view` | View MCP status and tokens |
| `mcp` | `mcp.edit` | Update global MCP switches and manage access tokens |

## Source Module Whitelist

The `role_module_access` table restricts which scraper modules each role may query:

- `admin` sees articles from every enabled and historical scraper module.
- Non-admin roles only receive articles from modules explicitly granted to their role inside personal push subscriptions and MCP queries.
- Configure access per module inside `Scraper Modules -> Access Control`.
- Requesting an article ID belonging to an unauthorized module over MCP returns not-found without leaking existence.

## MCP Quotas

Each role exposes two MCP quota fields:

- `mcp_rate_limit_rpm`: Maximum requests per minute. `0` disables rate limiting. Exceeding the limit returns HTTP `429` with a `Retry-After` header.
- `mcp_max_results`: Maximum items returned by a single tool call. Requests asking for a larger `limit` return HTTP `429`.
