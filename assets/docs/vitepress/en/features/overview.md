# Dashboard Overview

The overview dashboard is the default landing page inside the admin panel. It surfaces live health indicators, plugin runtime readiness, and audit events.

![Dashboard Overview](../../images/overview.png)

## Status Cards

- API status: live health of the backend HTTP service.
- Database status: active connectivity to SQLite, MySQL, or PostgreSQL.
- Core version: current running build with optional GitHub release update check.
- Active modules: count of enabled scraper and push modules.
- Scraped articles: total news records persisted in the database.
- Classification engine: active global provider (`none`, `onnx`, or `llm`) and summary status.

## Runtime Inspection

`GET /api/dashboard/system/runtimes` probes host availability and versions for Python and Node.js. Check this before installing external plugins.

## System Event Logs

The event table records sign-ins, account changes, extension installs, task runs, and configuration edits. Filter events by:

- Level (`info`, `warn`, `error`)
- Category (dynamically collected from recorded events)
- Keyword search across messages
- Calendar date, sort order, and pagination

Configure retention under `System Settings -> System`:

- `event_max_count`: maximum retained event rows, defaulting to `1000`.
- `event_max_days`: maximum retention age in days, defaulting to `30`.
