package repository

import (
	"database/sql"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/models"
)

type ScoreboardRepository struct {
	db *sql.DB
}

func NewScoreboardRepository(db *sql.DB) *ScoreboardRepository {
	return &ScoreboardRepository{db: db}
}

const scoreboardSelectCols = `
    s.score_id,
    s.user_id,
    u.username,
    s.total_questions,
    s.total_correct,
    s.total_wrong,
    COALESCE(s.total_time_seconds, 0) AS total_time_seconds,
    COALESCE(s.avg_time_seconds,   0) AS avg_time_seconds,
    s.total_points
`

func (r *ScoreboardRepository) GetByUserID(userID int64) (*models.Scoreboard, error) {
	s := &models.Scoreboard{}
	err := r.db.QueryRow(
		`SELECT `+scoreboardSelectCols+`
		 FROM scoreboard s
		 JOIN users u ON u.user_id = s.user_id
		 WHERE s.user_id = ?`,
		userID,
	).Scan(&s.ScoreID, &s.UserID, &s.Username, &s.TotalQuestions, &s.TotalCorrect, &s.TotalWrong,
		&s.TotalTimeSeconds, &s.AvgTimeSeconds, &s.TotalPoints)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (r *ScoreboardRepository) Top(limit int) ([]models.Scoreboard, error) {
	rows, err := r.db.Query(
		`SELECT `+scoreboardSelectCols+`
		 FROM scoreboard s
		 JOIN users u ON u.user_id = s.user_id
		 ORDER BY s.total_points DESC, s.avg_time_seconds ASC
		 LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []models.Scoreboard{}
	for rows.Next() {
		var s models.Scoreboard
		if err := rows.Scan(&s.ScoreID, &s.UserID, &s.Username, &s.TotalQuestions, &s.TotalCorrect, &s.TotalWrong,
			&s.TotalTimeSeconds, &s.AvgTimeSeconds, &s.TotalPoints); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

// Initialize creates a zero scoreboard row for the user if none exists.
func (r *ScoreboardRepository) Initialize(userID int64) error {
	_, err := r.db.Exec(`
		INSERT INTO scoreboard
		    (user_id, total_questions, total_correct, total_wrong,
		     total_time_seconds, avg_time_seconds, total_points)
		VALUES (?, 0, 0, 0, 0, 0, 0)
		ON CONFLICT(user_id) DO NOTHING
	`, userID)
	return err
}

// AddResults reads the user's current scoreboard, applies a single answer
// (correct or wrong), and writes the updated totals back in one transaction.
// Points are only added when the answer is correct.
func (r *ScoreboardRepository) AddResults(userID int64, isCorrect bool, timeSeconds float64, points int) (*models.Scoreboard, error) {
	tx, err := r.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	current := &models.Scoreboard{}
	err = tx.QueryRow(
		`SELECT `+scoreboardSelectCols+`
		 FROM scoreboard s
		 JOIN users u ON u.user_id = s.user_id
		 WHERE s.user_id = ?`,
		userID,
	).Scan(&current.ScoreID, &current.UserID, &current.Username, &current.TotalQuestions, &current.TotalCorrect, &current.TotalWrong,
		&current.TotalTimeSeconds, &current.AvgTimeSeconds, &current.TotalPoints)
	if err != nil {
		return nil, err
	}

	current.TotalQuestions++
	current.TotalTimeSeconds += timeSeconds
	if isCorrect {
		current.TotalCorrect++
		current.TotalPoints += points
	} else {
		current.TotalWrong++
	}
	if current.TotalQuestions > 0 {
		current.AvgTimeSeconds = current.TotalTimeSeconds / float64(current.TotalQuestions)
	}

	if _, err := tx.Exec(`
		UPDATE scoreboard SET
		    total_questions    = ?,
		    total_correct      = ?,
		    total_wrong        = ?,
		    total_time_seconds = ?,
		    avg_time_seconds   = ?,
		    total_points       = ?
		WHERE user_id = ?
	`,
		current.TotalQuestions, current.TotalCorrect, current.TotalWrong,
		current.TotalTimeSeconds, current.AvgTimeSeconds, current.TotalPoints,
		userID,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return current, nil
}

func (r *ScoreboardRepository) DeleteAll() error {
	_, err := r.db.Exec(`DELETE FROM scoreboard`)
	return err
}

func (r *ScoreboardRepository) Reset(userID int64) (*models.Scoreboard, error) {
	res, err := r.db.Exec(`
		UPDATE scoreboard SET
		    total_questions    = 0,
		    total_correct      = 0,
		    total_wrong        = 0,
		    total_time_seconds = 0,
		    avg_time_seconds   = 0,
		    total_points       = 0
		WHERE user_id = ?
	`, userID)
	if err != nil {
		return nil, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return nil, err
	}
	if n == 0 {
		return nil, sql.ErrNoRows
	}
	return r.GetByUserID(userID)
}
