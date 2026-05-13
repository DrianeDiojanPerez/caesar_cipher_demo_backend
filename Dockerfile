ARG GO_VERSION=1
FROM golang:${GO_VERSION}-bookworm as builder

WORKDIR /usr/src/app
COPY go.mod go.sum ./
RUN go mod download && go mod verify
COPY . .

RUN go build -v -o /run-app .

# Build the goose CLI without CGO so it embeds modernc.org/sqlite.
RUN CGO_ENABLED=0 go install github.com/pressly/goose/v3/cmd/goose@latest


FROM debian:bookworm

COPY --from=builder /run-app /usr/local/bin/
COPY --from=builder /go/bin/goose /usr/local/bin/
COPY --from=builder /usr/src/app/internal/db/migrations /app/migrations

WORKDIR /app

# The app runs goose Up on startup via the embedded migrations.
# For manual ops inside the container, use the CLI, e.g.:
#   goose -dir /app/migrations sqlite3 /data/app.db status
CMD ["run-app"]
