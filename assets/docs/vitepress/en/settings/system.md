# System Settings

System Settings centralizes site metadata, localization, logging, event retention, proxy routing, and SMTP email transport.

![System Settings](../../images/system-config.png)

## Site Basics

| Setting | Default | Description |
| --- | --- | --- |
| `system_version` | Read-only | Running core version |
| `server_name` | `Utopia Daily` | Instance name shown in dashboard and emails |
| `site_description` | `Modular news aggregation platform` | Site summary |
| `base_url` | `http://localhost:5197` | Public base URL for email links and MCP hints |
| `default_locale` | `en_US` | Default interface language |
| `timezone` | `UTC` | IANA timezone for scheduler and display |

Twelve locales ship built-in: `zh_CN`, `zh_TW`, `en_US`, `ja_JP`, `ko_KR`, `fr_FR`, `de_DE`, `ru_RU`, `it_IT`, `es_ES`, `pt_PT`, and `pt_BR`.

## Logging & Event Retention

| Setting | Default | Description |
| --- | --- | --- |
| `log_level` | `info` | Runtime verbosity: `debug`, `info`, `warn`, `error` |
| `log_permanent_level` | `error` | Permanent archive level: `error`, `warn`, `none` |
| `event_max_count` | `1000` | Max audit event rows stored |
| `event_max_days` | `30` | Max retention window in days |

## Proxy Pool

Manage reusable `http`, `https`, and `socks5` proxy nodes with unique names, `no_proxy` bypass lists (default `localhost,127.0.0.1,::1`), enable toggles, and live connectivity tests reporting status codes and latency.

Proxy precedence:

1. Per-module proxy override on a scraper or push module.
2. Global proxy selected by `global_proxy_id`.
3. Direct connection when `global_proxy_id` is `0`.

A built-in SOCKS bridge supports external runtimes that lack native SOCKS5 handling.

## Global Task Timeout

`task_timeout_seconds` sets the default subprocess timeout in seconds (default `30`). Individual modules can override this value.

## Security & Access Policy

![System Security Settings](../../images/system-security.png)

Adjust self-registration, default role assignment, PoW difficulty, JWT lifetimes, lockout thresholds, forced 2FA, and personal push quotas under `System Settings -> Security`.

## SMTP Server

![SMTP Settings](../../images/system-smtp.png)

Global SMTP sends registration activation emails, password reset emails, and serves as the default transport for `smtp_pusher`.

| Setting | Default | Description |
| --- | --- | --- |
| `smtp_enabled` | `false` | Enable global SMTP |
| `smtp_host` | Empty | Mail server hostname |
| `smtp_port` | `465` | Mail server port |
| `smtp_encryption` | `ssl` | `ssl`, `tls`, or `none` |
| `smtp_from` | Empty | Sender address |
| `smtp_from_name` | `Utopia Daily` | Sender display name |
| `smtp_user` | Empty | SMTP username |
| `smtp_password` | Empty | SMTP password stored masked |

Use the built-in test email button to confirm TLS handshake and credentials before saving.
