# WTrain

A self-hosted training log for one person. Log each workout set by set from your phone, online or offline, and WTrain works out what to train next, your personal bests, trends and plateaus from what you logged.

It is one Go binary that serves the web app, a REST API and a health check, and stores everything in one SQLite file. Nothing leaves your server.

## Install

### Linux with systemd

As root:

```sh
curl -fsSLO https://raw.githubusercontent.com/spushjo/wtrain/main/install.sh
sh install.sh
```

The installer downloads the latest release and checks it against its `SHA256SUMS`. It creates a `wtrain` user and `/var/lib/wtrain`, picks a random port and a random private base path such as `/k3d9x2qv/`, then starts `wtrain.service` and a daily backup timer. When it finishes it prints the owner's password and the URL to open; keep both. Use `sh install.sh --version v1.2.3` for a given release, and `sh install.sh --upgrade` to upgrade in place. Upgrades keep your settings and back up the database first.

### Docker

```sh
curl -fsSLO https://raw.githubusercontent.com/spushjo/wtrain/main/docker-compose.yml
docker compose up -d
docker compose logs wtrain   # the first start prints the owner's password
```

WTrain listens on port 8484 and keeps its data in `./data`.

### Other platforms

Download the archive for your platform from the releases page, check it with `SHA256SUMS`, and run `wtrain run`. Configuration is read from `WTRAIN_*` environment variables: `WTRAIN_LISTEN` (default `:8484`), `WTRAIN_BASE_PATH`, `WTRAIN_DATA_DIR`, TLS, proxies and logging. [06-architecture.md, "Configuration"](docs/spec/06-architecture.md#configuration) lists every variable.

## Use

Open the URL and sign in as `owner`. WTrain asks you to choose your own password, then your time zone and units, and Today's checklist walks you through creating your first exercises. Then:

- **Today** shows what to train next and what changed since last time. Starting a workout opens the log, which records it one set at a time, prefilled from your plan. Logging keeps working without a signal and syncs when you are back online.
- **History** lists every workout. **Exercises** opens each exercise's progress: its chart, bests and trend.
- **Settings → Data** downloads all sets as CSV, everything as JSON, or a backup of the database.

From the server's shell:

| Command | What it does |
| --- | --- |
| `wtrain admin url` | Print the address other devices open. |
| `wtrain admin reset-password` | Set a new owner password and sign out every device. |
| `wtrain token create --name N --scopes read,write` | Create an API token for scripts. |
| `wtrain backup --dir DIR --keep N` | Write a dated backup and keep the newest N. |
| `wtrain restore FILE` | Replace the database with a backup (stop the server first). |
| `wtrain version` | Print the version and schema. |

The API is described by the OpenAPI document the server serves under `api/v1/openapi.json`.

## Develop

You need Go 1.27, Node 26, Python 3.12 or later and GNU make.

```sh
make deps                                    # Go modules, npm packages, git hooks
(cd frontend && npx playwright install chromium)
make dev                                     # Go server on :8484, Vite on :5173
make verify                                  # every check CI runs before review
```

`make help` lists every target. The specification is in [docs/spec](docs/spec/PLAN.md), the decisions behind it are in [docs/adr](docs/adr/README.md), and contributors and coding agents follow [.github/claude/](.github/claude/CLAUDE.md), starting from `CLAUDE.md` and `SESSION_PROMPT.md`.
