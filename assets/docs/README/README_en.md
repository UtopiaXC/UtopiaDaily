# Utopia Daily

> A Modular Information Aggregation And Processing System With Push Tools

[简体中文](../../../README.md) | English | [日本語](README_ja.md) | [한국어](README_ko.md) | [繁體中文](README_zh-TW.md)

A modular platform for news collection, analysis, and distribution, featuring an extensible plugin store, scheduled task execution, a visual admin dashboard, and a clean newspaper reader frontend.

Inspired by: [TrendRadar](https://github.com/sansan0/TrendRadar)

## Demo

[UtopiaXC Daily](https://daily.utopiaxc.com/)  
To avoid legal risks, the online demo only exposes a subset of public sources in the reader frontend with registration disabled. For the full experience, deploy locally with Docker.

## Documentation

Visit [Utopia Daily Docs](https://docs-ud.utopiaxc.com/en/) for full guides and references.

## Disclaimer

This project is a general-purpose data processing and information aggregation framework intended to improve personal reading and indexing efficiency. Do not use it to build plugins or modules that violate local laws, infringe copyrights, or illegally access computer systems.

This repository is not responsible for the legality of any third-party plugins built on this framework. All legal risks and consequences arising from usage lie solely with the user. Please use it only for compliant technical research and personal study.

## Quick Start

### Method 1: Docker (Recommended)

A sample [docker-compose.example.yml](../../../docker-compose.example.yml) is provided at the repository root. Copy and adjust it as needed, then start the container:

```bash
cp docker-compose.example.yml docker-compose.yml
docker compose up -d
```

You can also start directly with `docker run`:

```bash
docker run -d \
  --name utopia-daily \
  --restart unless-stopped \
  -p 5197:5197 \
  -v $(pwd)/data:/app/data \
  -e TZ=Asia/Shanghai \
  ghcr.io/utopiaxc/utopia_daily:latest
```

All persistent configs, databases, logs, models, plugins, and themes are stored under `./data`, so backups and migrations only require syncing that directory. On first launch, a one-time setup token is printed to the console log and written to `data/config/config.yaml`. Visit `http://localhost:5197` to finish initialization.

### Method 2: Run Directly

**Prebuilt Binary**

Download the archive for your OS and architecture from Releases, extract it, adjust `data/config/config.yaml` based on [config.example.yaml](../../../data/config/config.example.yaml), and start the binary:

```bash
# Linux / macOS
./utopia_daily

# Windows PowerShell
.\utopia_daily.exe
```

**Build from Source**

Install Go, Node.js, and npm first. If you plan to run external Python or Node.js plugins, make sure Python and Node.js runtimes are also installed.

```bash
cd web/dashboard && npm ci && npm run build
cd ../newspaper && npm ci && npm run build
cd ../..
go build -o utopia_daily ./cmd/utopia_daily
./utopia_daily
```

The server listens on port `5197` by default. Pass `-config` to specify a custom config file path. Use the setup token printed in the terminal or stored in `config.yaml` to activate the system on first boot.

### Environment Variables

Besides editing `data/config/config.yaml`, runtime parameters can be overridden with environment variables:

- Server listening: `UDAILY_SERVER_HOST`, `UDAILY_SERVER_PORT`, `UDAILY_SERVER_MODE`
- Public base URL: `UDAILY_BASE_URL`
- Database: `UDAILY_DB_DRIVER`, `UDAILY_DB_DSN`
- Security secret: `UDAILY_JWT_SECRET`
- Storage and logging: `UDAILY_PLUGINS_DIR`, `UDAILY_CACHE_DIR`, `UDAILY_LOG_LEVEL`

## External Plugins

An online extension store is built in so you can download scraper plugins, push plugins, and frontend themes directly. The official store only provides legally safe plugins. This repository assumes no responsibility for third-party sources or custom scraping targets.

Guides for building extensions and store repositories:
- Store Protocol: [Store Protocol](https://docs-ud.utopiaxc.com/en/development/store-protocol)
- Plugin Specification: [Plugin SPEC](https://docs-ud.utopiaxc.com/en/development/plugin-spec)
- Theme Specification: [Theme SPEC](https://docs-ud.utopiaxc.com/en/development/theme-spec)

## MCP

Utopia Daily includes a built-in MCP server so you can integrate it with AI agents such as OpenClaw to query collected news, tags, and statistics. See the [MCP Guide](https://docs-ud.utopiaxc.com/en/integration/mcp) for details.

## Donations

Please do not send money to this project through any channel or by any means.  
If you would like to contribute, please consider donating to a charity or the Open Source Initiative (OSI).
