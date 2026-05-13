-- +goose Up
CREATE TABLE users (
    user_id   INTEGER PRIMARY KEY AUTOINCREMENT,
    unique_id TEXT NOT NULL UNIQUE,
    username  TEXT NOT NULL UNIQUE
);

-- +goose Down
DROP TABLE users;
