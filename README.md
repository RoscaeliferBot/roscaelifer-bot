# Roscalifer

An intelligent Dashboard built using tanstack start.

Hi, I’m @NathanMiguel, and I’m developing a bot to help me moderate my community and streamline some tasks using AI.

This project is currently for my personal use, but I hope to monetize it in the future and turn it public for everyone to use. 😄

Two services, the same token, with no communication between them:

| Service | Purpose | Run |
|---|---|---|
| `bot` | Slash commands, modals, automod, and booster role removal | `go run ./cmd/bot` |
| `cards` | Join, leave, ban, and boost events: queue and card generation | `go run ./cmd/cards` |

Run both. In the Discord Developer Portal, the **Server Members** and **Message Content** intents must be enabled.

## Rate limiting
- disgo: per-route buckets and waits on 429 responses.
- `internal/shared/ratelimit`: per-service requests-per-second limit and blocking after accumulating 401/403/429 responses.
- `internal/cards/queue`: one card at a time, minimum interval, size limit, deduplication, expiration, and retries.

The queue is stored in memory: restarting `cards` discards anything that was not sent in time.

## Deploy
    go run ./tools/package bot     # dist/bot.zip
    go run ./tools/package cards   # dist/cards.zip

The ZIP files include `.env`: do not share them.

## Card preview
    CARD_PREVIEW=/tmp go test ./internal/cards/render

## API

Huma + chi + GORM + PostgreSQL, with login via Discord OAuth2 (disgo).

### First run
1. In the [Developer Portal](https://discord.com/developers/applications), under **OAuth2**, copy the Client ID and Client Secret and register the redirect URI `http://localhost:8080/auth/discord/callback`.
2. Copy the API and migration sections from `.env.example` into your `.env`.
3. Start the database, apply the migrations, and run the API:

```sh
docker compose up -d --wait postgres
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up
go run ./cmd/api
```

| URL | Description |
|---|---|
| http://localhost:8080/docs | Scalar |
| http://localhost:8080/swagger | Swagger UI |
| http://localhost:8080/openapi.json | Download the OpenAPI specification as JSON |
| http://localhost:8080/openapi.yaml | Download the OpenAPI specification as YAML |
| http://localhost:8080/auth/discord/login | Log in (open in a browser) |

After logging in, private routes work in Scalar and Swagger because the session cookie is included.

Set `APP_ENV=production` in the production environment to disable Scalar, Swagger, OpenAPI JSON/YAML, and schemas. Also configure `LOGIN_REDIRECT` to point to your frontend page; without it, the API will not start in production. In the local environment, `APP_ENV=development` (the default) keeps the documentation enabled and redirects to `/docs`.

### Migrations
goose reads the `GOOSE_*` variables from `.env`.

```sh
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 status              # check migration status
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 up                  # apply pending migrations
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 down                # roll back the latest migration (deletes data)
go run github.com/pressly/goose/v3/cmd/goose@v3.30.2 create migration_name sql # create a new migration
```

When creating a table, write the migration and the struct in `internal/shared/model`. Do not edit a migration that has already been applied in production.

### Docker
    docker build -f cmd/api/Dockerfile -t roscaelifer-api .

Environment variables are passed at runtime; `.env` is not included in the image.

### Tests
    go test ./internal/api

## Per-server configuration

Configuration is stored in the `guild_settings` table, and only the **owner** and **administrators** can change it. `bot` and `cards` cache the settings for 30 seconds.

Defaults for a new server: only the owner can use `/moderate`, the mousetrap is disabled, and no booster role or links are configured.

| Route | Description |
|---|---|
| `GET /guilds/{guild_id}/settings` | Everything |
| `PUT .../settings/moderation` | Roles and `/moderate` actions |
| `PUT .../settings/automod` | Mousetrap |
| `PUT .../settings/general` | Announcement channel and booster role |
| `PUT .../settings/socials` | `/social` links |

Each `PUT` replaces the entire section. Log in first at `/auth/discord/login`.

### Values from the old JSON files
`PUT .../moderation`
```json
{"role_ids": ["1254151838287138887", "1254154469428691035"], "actions": ["delete_message", "timeout", "kick", "ban", "unban"]}
```
`PUT .../general`
```json
{"announcement_channel_id": "1273056464705032304", "booster_role_id": "1370417775465467924"}
```
`PUT .../automod`
```json
{"mousetrap_enabled": true, "mousetrap_channel_id": "1463941250464878735", "long_member_days": 7}
```
`PUT .../socials`
```json
{"portfolio": "https://nathanmiguel.discloud.dev/", "youtube": "https://www.youtube.com/@NathanMiguel1", "instagram": "https://www.instagram.com/nathan_cmiguel/", "github": "https://github.com/nathancmiguel", "x": "https://x.com/nathancmig", "fab": "https://www.fab.com/sellers/Nathan%20Miguel"}
```

`bot`, `cards`, and `api` now require `DATABASE_URL`; `api` also requires `BOT_TOKEN`.
