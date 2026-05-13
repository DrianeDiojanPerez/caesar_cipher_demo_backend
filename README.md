# caesar_cipher_demo_backend

A small Go API for a Caesar-cipher quiz game: users register, answer
questions, and accumulate a scoreboard of correct/wrong totals, time
spent, and points.

Stack: Go + [Echo v4](https://echo.labstack.com/) + SQLite
(via [modernc.org/sqlite](https://gitlab.com/cznic/sqlite), no CGO) +
[goose](https://github.com/pressly/goose) for schema migrations.

## Project layout

```
.
├── main.go                       wiring + routes
├── internal/
│   ├── db/
│   │   ├── db.go                 connection + goose-driven migrations
│   │   └── migrations/*.sql      goose migration files (embedded)
│   ├── models/models.go          User, Scoreboard structs
│   ├── repository/               DB access (one file per aggregate)
│   │   ├── user_repo.go
│   │   └── scoreboard_repo.go
│   └── handler/                  HTTP handlers (Echo)
│       ├── user_handler.go
│       └── scoreboard_handler.go
├── Dockerfile                    two-stage build, ships app + goose CLI
└── fly.toml                      Fly.io deploy config
```

## Schema

Two tables, both auto-incrementing primary keys:

- **users** — `user_id`, `unique_id` (UUID), `username`
- **scoreboard** (one row per user, FK + UNIQUE on `user_id`) —
  `total_questions`, `total_correct`, `total_wrong`,
  `total_time_seconds`, `avg_time_seconds`, `total_points`

`avg_time_seconds` is recomputed from the running totals on each write.

## API

Health:

```
GET  /
```

Users:

```
POST /users                       body: {"username": "..."}
```

Scoreboard:

```
GET  /scoreboard?limit=10         leaderboard: total_points DESC, avg_time ASC
GET  /scoreboard/:user_id         one user's totals
POST /scoreboard/:user_id/results body: {"is_correct": bool,
                                         "time_seconds": float,
                                         "points": int}
POST /scoreboard/:user_id/reset   zero out the user's totals
```

`POST .../results` is single-answer: each call increments
`total_questions`, adds `time_seconds`, and either bumps
`total_correct` (and `total_points` by `points`) or bumps
`total_wrong` (points ignored). It reads the current row, mutates,
and writes back inside one transaction.

## Run locally

```
go run .                          # starts on :8080 (or $PORT)
```

The SQLite file is `./app.db` locally, or `/data/app.db` if a
`/data` directory exists (Fly.io persistent volume). WAL mode and
foreign keys are enabled on every connection.

## Migrations (goose)

Migrations live in `internal/db/migrations/` and are embedded into
the binary via `//go:embed`. `db.Migrate()` runs all pending `Up`
migrations on startup, so just starting the app is enough.

To create a new migration during development:

```
goose -dir internal/db/migrations create describe_change sql
```

To check state or roll back against your local DB:

```
goose -dir internal/db/migrations sqlite3 app.db status
goose -dir internal/db/migrations sqlite3 app.db down
```

The goose CLI is also shipped inside the Docker image at
`/usr/local/bin/goose`, with migrations copied to `/app/migrations`,
so you can shell into a running container and run the same commands
against `/data/app.db`.

## Docker

```
docker build -t caesar-quiz .
docker run -p 8080:8080 -v $(pwd)/data:/data caesar-quiz
```

The runtime image is `debian:bookworm` and contains only the app
binary and the goose CLI — both built with `CGO_ENABLED=0` so no
system libraries are required.

## Deploy

```
fly deploy
```

See `fly.toml`. The app binds to `$PORT` (8080 by default) and the
SQLite file lives on a Fly volume mounted at `/data`.
