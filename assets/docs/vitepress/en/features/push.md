# Push Subscriptions

Push delivery operates in two layers: global push channels maintained by administrators and personal multi-task subscriptions configured by individual users. Digests are pre-rendered server-side into HTML, Markdown, and plain text via Go templates.

## Global Push Modules

![Push Modules](../../images/push-modules.png)

The built-in `smtp_pusher` module inherits global SMTP settings by default. Enable `override_smtp` to supply dedicated SMTP credentials for digest delivery only.

Nine official store push plugins are available:

| Module ID | Name | Runtime | Transport |
| --- | --- | --- | --- |
| `bark_pusher` | Bark iOS Push | `python` | APNs notifications through Bark server |
| `dingtalk_pusher` | DingTalk Bot | `python` | Markdown digests via group robot webhook |
| `discord_pusher` | Discord Webhook | `python` | Embedded messages via Discord Webhook API |
| `feishu_pusher` | Feishu Bot | `python` | Interactive cards via Feishu group bot webhook |
| `gotify_pusher` | Gotify Push | `python` | Real-time Markdown alerts via self-hosted Gotify |
| `qq_onebot_pusher` | QQ Bot OneBot v11 | `python` | HTTP API compatible with NapCat and Lagrange |
| `telegram_pusher` | Telegram Bot Push | `python` | Telegram Bot API for chats, groups, or channels |
| `webhook_pusher` | Generic Webhook | `python` | HTTP POST structured payloads to custom endpoints |
| `wecom_pusher` | WeCom Group Bot | `python` | Markdown digests via WeCom robot webhook |

Each module supports enabling, preparing runtimes, proxy overrides, timeout overrides, connection testing, and delivery log inspection.

## Push Digest Themes

![Push Themes and Live Preview](../../images/push-themes.png)

Manage digest templates inside `Push Modules`:

- Built-in `push_classic` broadsheet email theme.
- Store theme `push_modern` card-based brief theme.
- Live preview for HTML, Markdown, and plain text output, customizable theme configs, and default selection.

## Personal Push Subscriptions

![Personal Push Settings](../../images/user-push.png)

Users with `user_push.settings` can create multiple independent tasks inside `My Push`:

- Task name and enabled toggle.
- Multiple push channels per task for fan-out delivery.
- Recipient target address or channel identifier.
- Selected compatible push theme.
- Multiple daily time slots or custom Cron expressions, plus manual run and test delivery.
- Global digest controls: title, `max_items`, `lookback_hours`, tag/summary/author visibility, AI title/summary/translation toggles, long content collapse, max content length, and max image count.

## Per-Source Overrides

Only scraper modules permitted by the user's role appear for selection. Enable `override_global` on any selected source to override:

- `max_items_override` and `lookback_hours_override`
- `summary_only` mode
- Display toggles for tags, summary, author, AI fields, and translations
- Tag filters with `any` (match any selected tag) or `all` (require every selected tag)

## Push Quotas

Limit per-user push resource usage under `System Settings -> Security`:

| Setting | Default | Description |
| --- | --- | --- |
| `user_push_max_tasks` | `5` | Maximum subscriptions per user |
| `user_push_max_schedules` | `4` | Maximum schedules per subscription |
| `user_push_min_interval_minutes` | `30` | Minimum interval between scheduled pushes |

## Delivery Logs

![Push Delivery Logs](../../images/push-logs.png)

`push_delivery_logs` records every attempt including user ID, channel module, recipient, status, article count, error code, and error details.
