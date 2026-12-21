# Overview

Utopia Daily is a modular platform for collecting, classifying, and distributing news. Inspired by [TrendRadar](https://github.com/sansan0/TrendRadar), it ships as a single Go binary embedding both the admin dashboard and the public newspaper reader. The core keeps zero site-specific scraping code; all data sources, third-party push channels, and extra themes are installed dynamically through the Extension Store.

## Core Capabilities

- Modular scrapers across Python, Node.js, and TypeScript runtimes with isolated dependencies.
- Cron scheduler for automated scraping and personal delivery plans with timezone support and execution history.
- Classification engine powered by local ONNX embeddings, Ollama, or OpenAI-compatible LLMs with 3-tier taxonomies, batching, AI titles, summaries, and 12-language translation.
- Multi-channel push delivery via built-in SMTP plus 9 store notification plugins, supporting personal multi-task subscriptions with source and tag filters.
- Public newspaper reader using sandboxed `iframe` themes for strict isolation.
- Extension Store supporting official and third-party HTTP JSON indexes with version checks, SHA-256 verification, and atomic rollback.
- Security stack including 23 RBAC permissions, module whitelists, PoW captcha, JWT rotation, TOTP 2FA, and WebAuthn passkeys.
- Built-in Streamable HTTP MCP server for AI assistants to query articles, tags, stats, and daily digests.

## Architecture

| Component | Stack | Responsibility |
| --- | --- | --- |
| Backend | Go, Gin, GORM | REST API, static asset hosting, MCP endpoint, task scheduler |
| Database | SQLite WAL, MySQL, PostgreSQL | Users, roles, modules, articles, tags, push logs |
| Admin Dashboard | Vue 3, Tailwind CSS | Setup wizard, module config, classification queue, access control |
| Newspaper Reader | Vue 3, sandboxed iframe | Public digest view, theme switcher, source and author filters |
| Plugin Runner | Python venv, Node.js, tsx | Stdio JSON subprocess execution for scrapers and pushers |
| Classifier | ONNX Runtime, Ollama, OpenAI API | Tag assignment, title rewriting, summarization, translation |

## Live Demo

Visit [UtopiaXC Daily](https://daily.utopiaxc.com/) to preview the public newspaper reader. Registration is disabled on the demo instance and only selected public sources are shown. Deploy locally with Docker to explore the full dashboard.

## Disclaimer

This project is a general-purpose information aggregation and processing framework intended for personal indexing and reading efficiency. Do not use it to build plugins that violate local laws, infringe copyrights, or illegally access computer systems.

This repository is not responsible for the legality of third-party plugins built on this framework. Users bear sole responsibility for any legal risks arising from their usage.
