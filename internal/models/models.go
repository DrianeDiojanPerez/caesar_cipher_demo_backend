package models

type User struct {
	UserID   int64  `json:"user_id"`
	UniqueID string `json:"unique_id"`
	Username string `json:"username"`
}

type Scoreboard struct {
	ScoreID          int64   `json:"score_id"`
	UserID           int64   `json:"user_id"`
	Username         string  `json:"username"`
	TotalQuestions   int     `json:"total_questions"`
	TotalCorrect     int     `json:"total_correct"`
	TotalWrong       int     `json:"total_wrong"`
	TotalTimeSeconds float64 `json:"total_time_seconds"`
	AvgTimeSeconds   float64 `json:"avg_time_seconds"`
	TotalPoints      int     `json:"total_points"`
}
