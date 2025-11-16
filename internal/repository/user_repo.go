package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// UserRepository exposes CRUD-style operations for users.
type UserRepository interface {
	// UpsertUser inserts a user or updates basic fields by user_id.
	UpsertUser(ctx context.Context, userID, username, teamName string, isActive bool) error
	// SetActive updates user's is_active flag.
	SetActive(ctx context.Context, userID string, isActive bool) error
	// GetByID fetches a user by id.
	GetByID(ctx context.Context, userID string) (UserRow, error)
	// GetTeamName returns user's team name.
	GetTeamName(ctx context.Context, userID string) (string, error)
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) UpsertUser(ctx context.Context, userID, username, teamName string, isActive bool) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO users (user_id, username, team_name, is_active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id) DO UPDATE SET
			username = EXCLUDED.username,
			team_name = EXCLUDED.team_name,
			is_active = EXCLUDED.is_active,
			updated_at = NOW()
	`, userID, username, teamName, isActive)
	return err
}

func (r *userRepository) SetActive(ctx context.Context, userID string, isActive bool) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE users SET is_active=$2, updated_at=NOW()
		WHERE user_id=$1
	`, userID, isActive)
	return err
}

func (r *userRepository) GetByID(ctx context.Context, userID string) (UserRow, error) {
	var row UserRow
	err := r.db.GetContext(ctx, &row, `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE user_id=$1
	`, userID)
	return row, err
}

func (r *userRepository) GetTeamName(ctx context.Context, userID string) (string, error) {
	var teamName string
	err := r.db.GetContext(ctx, &teamName, `SELECT team_name FROM users WHERE user_id=$1`, userID)
	return teamName, err
}


