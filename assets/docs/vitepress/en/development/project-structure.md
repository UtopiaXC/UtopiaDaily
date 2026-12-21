# Project Structure

Utopia Daily embeds two Vue 3 single-page applications inside a single Go binary, while keeping official store extensions under `store/`.

## Repository Layout

```text
UtopiaDaily/
├── cmd/
│   └── utopia_daily/       # Entry point and dependency wiring
├── internal/
│   ├── classification/     # ONNX local classifier, LLM classifier, translation
│   ├── common/             # Error codes and response helpers
│   ├── config/             # YAML loader, env overrides, timezone, field registry
│   ├── database/           # DB drivers, migrations, permissions, seeders
│   ├── event/              # Event bus and database audit recorder
│   ├── i18n/               # 12 locale bundles and default taxonomies
│   ├── logger/             # Structured logging and permanent log rotation
│   ├── mcp/                # Streamable HTTP MCP server
│   ├── model/              # GORM models
│   ├── module/             # Plugin contract, external runner adapter, SMTP pusher
│   ├── pkg/                # Mailer, SOCKS bridge, subprocess runner, i18n assembler
│   ├── repository/         # Data access layer
│   ├── runtime/            # Python and Node.js detection
│   ├── scheduler/          # Cron scheduler
│   ├── security/           # PoW captcha, JWT, TOTP, WebAuthn store, middleware
│   ├── service/            # Business logic services
│   ├── theme/              # Theme registry, built-in push theme, Go renderer
│   └── transport/http/     # Gin routes and HTTP controllers
├── web/
│   ├── dashboard/          # Vue 3 admin dashboard
│   ├── newspaper/          # Vue 3 public newspaper reader
│   └── embed.go            # Go embed entry point
├── store/                  # Official store packages, sources, and store.json
├── data/                   # Persistent runtime directory and example config
├── assets/                 # Protocol specs, release notes, VitePress docs
│   └── docs/vitepress/     # VitePress documentation site
├── Dockerfile
└── docker-compose.example.yml
```

## Backend Layers

- `transport/http`: route registration, auth middleware, validation, and JSON responses (`internal/transport/http/router.go`).
- `service`: business rules, role whitelist filtering, atomic store installs, classification queue orchestration.
- `repository`: GORM queries abstracting SQLite, MySQL, and PostgreSQL.
- `module`: unified scraper and push contracts plus stdio JSON subprocess execution.

## Local Development Workflow

1. Build the admin dashboard:

```bash
cd web/dashboard
npm ci
npm run build
```

2. Build the public newspaper reader:

```bash
cd web/newspaper
npm ci
npm run build
```

3. Test and run the Go backend:

```bash
go test ./...
go run ./cmd/utopia_daily
```

4. Preview this documentation site locally:

```bash
cd assets/docs/vitepress
npm install
npm run docs:dev
```
