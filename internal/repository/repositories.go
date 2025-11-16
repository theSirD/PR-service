package repository

import "github.com/jmoiron/sqlx"

type Repositories struct {
	Teams TeamRepository
	Users UserRepository
	PRs   PRRepository
	Stats StatsRepository
}

func NewRepositories(db *sqlx.DB) Repositories {
	return Repositories{
		Teams: NewTeamRepository(db),
		Users: NewUserRepository(db),
		PRs:   NewPRRepository(db),
		Stats: NewStatsRepository(db),
	}
}


