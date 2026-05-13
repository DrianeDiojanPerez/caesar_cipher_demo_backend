package repository

import (
	"database/sql"

	"github.com/DrianeDiojanPerez/caesar_cipher_demo_backend/internal/models"
	"github.com/google/uuid"
)

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(username string) (*models.User, error) {
	uniqueID := uuid.NewString()

	res, err := r.db.Exec(
		`INSERT INTO users (unique_id, username) VALUES (?, ?)`,
		uniqueID, username,
	)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *UserRepository) GetByID(id int64) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(
		`SELECT user_id, unique_id, username FROM users WHERE user_id = ?`,
		id,
	).Scan(&u.UserID, &u.UniqueID, &u.Username)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) GetByUsername(username string) (*models.User, error) {
	u := &models.User{}
	err := r.db.QueryRow(
		`SELECT user_id, unique_id, username FROM users WHERE username = ?`,
		username,
	).Scan(&u.UserID, &u.UniqueID, &u.Username)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (r *UserRepository) List() ([]models.User, error) {
	rows, err := r.db.Query(
		`SELECT user_id, unique_id, username FROM users ORDER BY user_id DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	users := []models.User{}
	for rows.Next() {
		var u models.User
		if err := rows.Scan(&u.UserID, &u.UniqueID, &u.Username); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, rows.Err()
}

func (r *UserRepository) DeleteAll() error {
	_, err := r.db.Exec(`DELETE FROM users`)
	return err
}

func (r *UserRepository) Delete(id int64) error {
	res, err := r.db.Exec(`DELETE FROM users WHERE user_id = ?`, id)
	if err != nil {
		return err
	}
	rows, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if rows == 0 {
		return sql.ErrNoRows
	}
	return nil
}
