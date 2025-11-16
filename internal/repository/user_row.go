package repository

// UserRow is a DB mapping struct for table users and related team-scoped queries.
type UserRow struct {
	UserID   string `db:"user_id"`
	Username string `db:"username"`
	TeamName string `db:"team_name"`
	IsActive bool   `db:"is_active"`
}


