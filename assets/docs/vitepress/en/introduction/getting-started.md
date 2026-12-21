# Quick Start

Utopia Daily listens on port `5197` by default. All persistent configs, databases, logs, models, plugins, and themes live inside the `data` directory. Back up or migrate an instance simply by syncing that folder.

## Docker Compose

Save the following as `docker-compose.yml` and run `docker compose up -d`:

```yaml
services:
  utopia-daily:
    image: ghcr.io/utopiaxc/utopia_daily:latest
    container_name: utopia-daily
    restart: unless-stopped
    ports:
      - "5197:5197"
    environment:
      TZ: Asia/Shanghai
      UDAILY_SERVER_HOST: 0.0.0.0
      UDAILY_SERVER_PORT: 5197
      UDAILY_SERVER_MODE: release
      UDAILY_BASE_URL: http://localhost:5197
      UDAILY_DB_DRIVER: sqlite
      UDAILY_DB_DSN: data/db/utopia_daily.db
    volumes:
      - ./data:/app/data
```

Or launch directly with `docker run`:

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v "$(pwd)/data:/app/data" \
  -e TZ=Asia/Shanghai \
  ghcr.io/utopiaxc/utopia_daily:latest
```

## Prebuilt Binary

Download the archive for your OS and architecture from [GitHub Releases](https://github.com/UtopiaXC/UtopiaDaily/releases), extract it, and run the binary:

```bash
# Linux / macOS
./utopia_daily

# Custom config file
./utopia_daily -config /path/to/config.yaml
```

```powershell
# Windows PowerShell
.\utopia_daily.exe

# Custom config file
.\utopia_daily.exe -config D:\utopia\config.yaml
```

Install Python, Node.js, or both on the host if you plan to run external scraper or push plugins.

## Build from Source

Requires Go, Node.js, and npm. Build both frontend bundles and then compile the Go binary:

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

Static assets are embedded directly into the Go executable via `embed`. No separate web server is required.

## First-Run Initialization

On first launch, Utopia Daily writes a one-time setup token to the console log and to `server.setup_token` inside `data/config/config.yaml`:

```text
========================================
SYSTEM ACTIVATION REQUIRED
Setup Token: 9b791a394e2dd861cfe02056c4192549
Config File: data/config/config.yaml
========================================
```

Open `http://localhost:5197/dashboard` and follow the wizard to configure site basics, optional SMTP settings, and the initial admin account.

![Initialization Wizard](../../images/init.png)

## Full Configuration File

`data/config/config.yaml` is generated automatically on first boot:

```yaml
site:
  name: Utopia Daily
  description: Modular news aggregation and distribution platform
  base_url: http://localhost:5197
  default_locale: en_US

server:
  host: 0.0.0.0
  port: 5197
  mode: release

database:
  driver: sqlite
  dsn: data/db/utopia_daily.db

storage:
  cache_dir: cache
  plugins_dir: data/plugins
  themes_dir: data/themes
  models_dir: data/models

security:
  jwt_secret: ""
  jwt_access_minutes: 120
  jwt_refresh_days: 30
  pow_difficulty: 50000
  max_login_attempts: 5
  lockout_minutes: 15
  allow_registration: false

smtp:
  enabled: false
  host: ""
  port: 465
  encryption: ssl
  from: ""
  from_name: Utopia Daily
  user: ""
  password: ""

logging:
  level: info
  dir: data/logs
  max_size_mb: 20
  max_backups: 10
  max_age_days: 30
  compress: true
  permanent_level: error
```

If `security.jwt_secret` is blank, shorter than 16 characters, or set to `CHANGE_ME`, a random 32-byte hex secret is generated and persisted at startup.

## Database Drivers

| Driver | Engine | DSN Example |
| --- | --- | --- |
| `sqlite` | SQLite WAL | `data/db/utopia_daily.db` |
| `postgres` | PostgreSQL | `host=127.0.0.1 user=utopia password=secret dbname=utopia_daily port=5432 sslmode=disable` |
| `mysql` | MySQL | `utopia:secret@tcp(127.0.0.1:3306)/utopia_daily?charset=utf8mb4&parseTime=True&loc=Local` |

SQLite automatically enables `WAL`, `busy_timeout=5000`, `synchronous=NORMAL`, and `foreign_keys=ON`.

## Environment Variable Overrides

Environment variables override values in `config.yaml`:

| Variable | Config Field | Description |
| --- | --- | --- |
| `UDAILY_SERVER_HOST` | `server.host` | Listen host |
| `UDAILY_SERVER_PORT` | `server.port` | Listen port |
| `UDAILY_SERVER_MODE` | `server.mode` | Mode: `release` or `debug` |
| `UDAILY_BASE_URL` | `site.base_url` | Public base URL |
| `UDAILY_DB_DRIVER` | `database.driver` | Driver: `sqlite`, `postgres`, `mysql` |
| `UDAILY_DB_DSN` | `database.dsn` | Database DSN |
| `UDAILY_JWT_SECRET` | `security.jwt_secret` | JWT signing key, also reads `JWT_SECRET` |
| `UDAILY_LOG_LEVEL` | `logging.level` | Log verbosity |
| `UDAILY_PLUGINS_DIR` | `storage.plugins_dir` | External plugins directory |
| `UDAILY_CACHE_DIR` | `storage.cache_dir` | Cache directory |
| `UDAILY_THEMES_DIR` | `storage.themes_dir` | External themes directory |
| `UDAILY_MODELS_DIR` | `storage.models_dir` | ONNX model storage directory |
| `UDAILY_LOG_DIR` | `logging.dir` | Log output directory |
