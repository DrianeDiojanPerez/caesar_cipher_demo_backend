-- +goose Up
CREATE TABLE scoreboard (
    score_id           INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id            INTEGER NOT NULL UNIQUE,
    total_questions    INTEGER NOT NULL,
    total_correct      INTEGER NOT NULL,
    total_wrong        INTEGER NOT NULL,
    total_time_seconds REAL,
    avg_time_seconds   REAL,
    total_points       INTEGER NOT NULL,
    FOREIGN KEY (user_id) REFERENCES users(user_id) ON DELETE CASCADE
);

CREATE INDEX idx_scoreboard_user   ON scoreboard(user_id);
CREATE INDEX idx_scoreboard_points ON scoreboard(total_points DESC);

-- +goose Down
DROP INDEX IF EXISTS idx_scoreboard_points;
DROP INDEX IF EXISTS idx_scoreboard_user;
DROP TABLE scoreboard;
