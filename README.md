# LoterViseBot (`TgBOT`)

![Go](https://img.shields.io/badge/Go-1.26-00ADD8?style=flat&logo=go&logoColor=white)
![PostgreSQL](https://img.shields.io/badge/PostgreSQL-16-4169E1?style=flat&logo=postgresql&logoColor=white)
![Docker](https://img.shields.io/badge/Docker-Compose-2496ED?style=flat&logo=docker&logoColor=white)

A concurrent Telegram bot written in Go with a custom, zero-framework Telegram Bot API client, PostgreSQL persistence, per-chat auto-reply triggers (text & stickers), and an interactive operator CLI.

---

## Features

- **Custom Auto-Reply Triggers** — Create, list, and delete per-chat triggers using either **text** or **stickers** as triggers and responses.
- **Role-Based Deletion** — Only the trigger's creator or a group chat administrator (verified via Telegram's `getChatAdministrators`) can delete a trigger.
- **Custom Telegram Bot API Client** — Built directly on Go's standard `net/http` using long polling (`getUpdates`), without third-party Telegram SDK wrappers.
- **Order-Preserving Worker Pool** — Incoming updates are sharded across a configurable pool of worker goroutines by `abs(chatID) % maxGoroutines`, processing different chats in parallel while preserving message ordering within each chat.
- **Interactive Operator CLI** — Send messages/stickers and delete messages directly from `stdin` while the bot is running.
- **PostgreSQL & Automated Migrations** — Schema migrations run automatically on startup via `migrate/migrate` before the bot container starts.
- **Background Housekeeping & Graceful Shutdown** — Periodic cleanup of stale records every 5 minutes and coordinated shutdown on `SIGINT`/`SIGTERM`.

---

## Tech Stack

| Layer | Technology |
| :--- | :--- |
| **Language** | Go `1.26.1` |
| **Database** | PostgreSQL `16` (`postgres:16-alpine`) |
| **DB Driver** | [`jackc/pgx/v5`](https://github.com/jackc/pgx) via `database/sql` |
| **Migrations** | [`migrate/migrate`](https://github.com/golang-migrate/migrate) |
| **Configuration** | [`joho/godotenv`](https://github.com/joho/godotenv) |
| **Containerization** | Multi-stage Docker build + Docker Compose |

---

## Project Structure

```text
.
├── cmd/
│   └── bot/
│       └── main.go                 # Application entrypoint, env loading, graceful shutdown
├── internal/
│   ├── bot/
│   │   ├── bot.go                  # Core bot loop, message/trigger/state handlers, cleanup ticker
│   │   ├── bot_commands.go         # Telegram slash-command handlers & validation
│   │   └── workers.go              # Sharded worker pool implementation
│   ├── cli/
│   │   └── cli.go                  # Interactive stdin CLI for operator commands
│   ├── storage/
│   │   └── storage.go              # PostgreSQL repository layer (pgx)
│   ├── telegram/
│   │   ├── client/
│   │   │   └── client.go           # Custom HTTP client for Telegram Bot API
│   │   ├── input_types.go          # Outgoing API request payloads
│   │   └── output_types.go         # Incoming API response models
│   └── utils/
│       └── utils.go                # Shared sentinel errors and helpers
├── migrations/
│   ├── 000001_init_schema.up.sql   # Initial PostgreSQL schema
│   └── 000001_init_schema.down.sql # Rollback migration
├── Dockerfile                      # Multi-stage Go build -> minimal Alpine image
├── docker-compose.yml              # PostgreSQL + migration job + bot service
└── .env.example                    # Environment variable template
```

### Architecture Overview

1. **Long Polling (`Bot.Fetch`)** continuously polls Telegram's `getUpdates` with a 60-second timeout.
2. **Sharded Dispatch** routes each update to worker `abs(chat.ID) % MAX_GOROUTINES`, ensuring sequential processing per chat and concurrent processing across chats.
3. **Message Pipeline (`fetchMessage`)** persists the message, then checks in order:
   1. **Expected State** (`EXPECTED_MESSAGES`) — multi-step flows such as creating or deleting a trigger.
   2. **Slash Commands** (`CommandList`) — `/start`, `/add_trigger`, etc.
   3. **Auto-Reply Triggers** (`TRIGGERS`) — case-insensitive text or sticker match.

---

## Bot Commands

Commands are registered automatically on startup via `setMyCommands`:

| Command | Scope | Description |
| :--- | :--- | :--- |
| `/start` | Private chats | Displays a welcome message and overview of capabilities. |
| `/add_trigger` | Groups & private chats | Starts a 2-step flow to register a text/sticker trigger and its response. |
| `/delete_trigger` | Groups & private chats | Deletes an existing trigger (creator or chat admin only). |
| `/chat_triggers` | Groups & private chats | Lists all triggers configured in the current chat. |
| `/my_triggers` | Groups & private chats | Lists all triggers created by the requesting user. |

---

## Interactive Operator CLI

While the bot is running, you can type commands into its standard input (in Docker, attach via `docker attach tg_bot`):

| Command | Prompts | Description |
| :--- | :--- | :--- |
| `sendmessage` | `ChatID`, `Text` | Sends a text message to the specified chat. |
| `sendsticker` | `ChatID`, `StickerFileID` | Sends a sticker by its Telegram `file_id`. |
| `deletemessage` | `ChatID`, `MessageID` | Deletes a specific message and marks it deleted in DB. |
| `deletelastmessage` | `ChatID` | Deletes the bot's most recent message in the specified chat. |

---

## Database Schema

Defined in [`migrations/000001_init_schema.up.sql`](migrations/000001_init_schema.up.sql):

- **`CHATS`** — Registered Telegram chats (`ChatID`, `USERNAME`, `TYPE`).
- **`STICKERS`** — Sticker metadata (`FileUniqueID`, `FileID`, `Emoji`, `SetName`).
- **`MESSAGES`** — Logged messages and stickers with soft-delete flag and timestamp.
- **`EXPECTED_MESSAGES`** — Per-`(ChatID, UserID)` conversation state machine for multi-step commands (`Trigger`, `TriggerResp`, `TriggerName`).
- **`TRIGGERS`** — Per-chat auto-reply rules (`TriggerType`, `Trigger`, `TriggerResp`, `RespType`).

---

## Getting Started

### Prerequisites

- **Docker & Docker Compose** (recommended)
- *Or for local development:* **Go 1.26+**, **PostgreSQL 16+**, and [`golang-migrate`](https://github.com/golang-migrate/migrate)

### 1. Configure Environment Variables

Copy `.env.example` to `.env` and fill in your values:

```bash
cp .env.example .env
```

| Variable | Required | Default (Docker) | Description |
| :--- | :---: | :--- | :--- |
| `TG_BOT_TOKEN` | Yes | — | Telegram bot token from [@BotFather](https://t.me/BotFather) |
| `MAX_GOROUTINES` | Yes | — | Number of worker goroutines in the update pool |
| `POSTGRES_USER` | Yes | `LtsBot` | PostgreSQL username |
| `POSTGRES_PASSWORD` | Yes | — | PostgreSQL password |
| `POSTGRES_DB` | Yes | `lts_tgbot_db` | PostgreSQL database name |
| `DB_URL` | Local only | Constructed in `docker-compose.yml` | Full PostgreSQL connection string (`postgres://user:pass@host:5432/db?sslmode=disable`) |

### 2. Run with Docker Compose (Recommended)

```bash
docker compose up -d --build
```

This starts three services in order:
1. **`db` (`postgre_db`)** — PostgreSQL 16 with healthchecks and a persistent volume (`tg_bot`).
2. **`db_init`** — Applies SQL migrations from `./migrations` once `db` is healthy.
3. **`bot` (`tg_bot`)** — Builds and runs the Go binary once migrations complete.

#### Useful Docker Commands

```bash
# View live bot logs
docker logs -f tg_bot

# Rebuild and restart only the bot after code changes
docker compose up -d --build --no-deps bot

# Attach to the interactive operator CLI (detach with Ctrl+P, Ctrl+Q)
docker attach tg_bot

# Inspect database tables via psql
docker exec -it postgre_db sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB"'

# Stop all services (preserves database volume)
docker compose down
```

### 3. Run Locally (Without Docker)

1. Start a local PostgreSQL instance and apply migrations:
   ```bash
   migrate -path ./migrations -database "postgres://<user>:<password>@localhost:5432/<db>?sslmode=disable" up
   ```
2. Add `DB_URL` to your `.env` file:
   ```env
   DB_URL=postgres://<user>:<password>@localhost:5432/<db>?sslmode=disable
   ```
3. Run the bot:
   ```bash
   go run ./cmd/bot
   ```

---

## Roadmap

- [ ] Built-in card game module
- [ ] Extended media support beyond text and stickers (animations, photos, etc.)
- [ ] Graceful PostgreSQL connection pool closing on shutdown
- [ ] Bulk trigger management commands (e.g. `/delete_all_triggers`)
