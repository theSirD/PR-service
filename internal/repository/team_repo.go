package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// TeamRepository provides team-scoped read/write operations and team-based user queries.
type TeamRepository interface {
	// CreateTeam inserts a new team by its unique name.
	CreateTeam(ctx context.Context, teamName string) error
	// TeamExists checks if a team with the given name exists.
	TeamExists(ctx context.Context, teamName string) (bool, error)
	// GetTeamMembers returns basic info about all members of a team.
	GetTeamMembers(ctx context.Context, teamName string) ([]UserRow, error)
	// GetActiveMembersExcept returns active team members excluding a single user.
	GetActiveMembersExcept(ctx context.Context, teamName, exceptUserID string) ([]UserRow, error)
	// GetActiveMembersExcludingList returns active team members excluding a list of user IDs.
	GetActiveMembersExcludingList(ctx context.Context, teamName string, exclude []string) ([]UserRow, error)
	// BulkDeactivateByTeam deactivates all active users in a team and returns their IDs.
	BulkDeactivateByTeam(ctx context.Context, teamName string) ([]string, error)
}

type teamRepository struct {
	db *sqlx.DB
}

func NewTeamRepository(db *sqlx.DB) TeamRepository {
	return &teamRepository{db: db}
}

func (r *teamRepository) CreateTeam(ctx context.Context, teamName string) error {
	_, err := r.db.ExecContext(ctx, `INSERT INTO teams (team_name) VALUES ($1)`, teamName)
	return err
}

func (r *teamRepository) TeamExists(ctx context.Context, teamName string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM teams WHERE team_name=$1)`, teamName)
	return exists, err
}

func (r *teamRepository) GetTeamMembers(ctx context.Context, teamName string) ([]UserRow, error) {
	rows := []UserRow{}
	err := r.db.SelectContext(ctx, &rows, `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = $1
		ORDER BY user_id ASC
	`, teamName)
	return rows, err
}

func (r *teamRepository) GetActiveMembersExcept(ctx context.Context, teamName, exceptUserID string) ([]UserRow, error) {
	res := []UserRow{}
	err := r.db.SelectContext(ctx, &res, `
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name=$1 AND is_active=true AND user_id<>$2
		ORDER BY user_id ASC
	`, teamName, exceptUserID)
	return res, err
}

func (r *teamRepository) GetActiveMembersExcludingList(ctx context.Context, teamName string, exclude []string) ([]UserRow, error) {
	res := []UserRow{}
	
	if len(exclude) == 0 {
		err := r.db.SelectContext(ctx, &res, `
			SELECT user_id, username, team_name, is_active
			FROM users
			WHERE team_name = $1 AND is_active = true
			ORDER BY user_id ASC
		`, teamName)
		return res, err
	}
	query, args, err := sqlx.In(`
		SELECT user_id, username, team_name, is_active
		FROM users
		WHERE team_name = ? AND is_active = true AND user_id NOT IN (?)
	`, teamName, exclude)
	if err != nil {
		return res, err
	}
	query = r.db.Rebind(query)
	err = r.db.SelectContext(ctx, &res, query, args...)
	return res, err
}

func (r *teamRepository) BulkDeactivateByTeam(ctx context.Context, teamName string) ([]string, error) {
	rows, err := r.db.QueryxContext(ctx, `
		UPDATE users SET is_active=false, updated_at=NOW()
		WHERE team_name=$1 AND is_active=true
		RETURNING user_id
	`, teamName)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}


