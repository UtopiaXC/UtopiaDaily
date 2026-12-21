# Extension Store

The Extension Store discovers, installs, updates, and uninstalls packages from HTTP/HTTPS JSON index repositories. A single store repository can publish four extension kinds:

| Kind | Target Directory | Description |
| --- | --- | --- |
| `scraper` | `data/plugins/scrapers/<id>/` | External scraper plugin |
| `push` | `data/plugins/push/<id>/` | External push channel plugin |
| `newspaper_theme` | `data/themes/newspaper/<id>/` | Sandboxed frontend reader theme |
| `push_theme` | `data/themes/push/<id>/` | Server-side push digest template |

![Scraper Extension Store](../../images/store.png)

Opening the store from Frontend Config or Push Modules filters the catalog automatically to the matching theme or channel kind:

![Frontend Theme Store](../../images/store-themes.png)

## Default Official Source

First boot seeds the official repository index:

```text
https://raw.githubusercontent.com/UtopiaXC/UtopiaDaily/main/store/store.json
```

The official store currently hosts 12 scrapers, 9 push plugins, 2 newspaper themes, and 1 push theme.

## Custom Store Sources

Admins with `store.manage` can add, edit, delete, and manually refresh third-party repository URLs. To host your own store repository, follow the [Store Protocol](/en/development/store-protocol).

## Installation Security

Every install and upgrade enforces:

- Core version check against `min_core_version`.
- Size caps: `4 MB` max index JSON, `50 MB` max archive.
- Lowercase hex `sha256` verification when provided in the index.
- Archive sanitization rejecting `../` traversal, absolute paths, symlinks, and hardlinks.
- Atomic install with automatic rollback on sync failure.
- Protection preventing store actions from overwriting or uninstalling built-in IDs.

## Updates

The store checks installed versions against enabled repositories and surfaces upgrade notices. Upgrading replaces package code while preserving module settings and schedules.
