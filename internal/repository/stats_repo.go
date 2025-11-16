package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

// StatsRepository exposes aggregate read-only queries for statistics endpoints.
type StatsRepository interface {
	// UserStats returns counts of PRs authored by user and PRs where user is assigned as reviewer.
	UserStats(ctx context.Context, userID string) (authored int64, assigned int64, err error)
	// Overview returns aggregate counts across the system: teams, users, PRs, reviewer assignments.
	Overview(ctx context.Context) (teams, users, prs, assignments int64, err error)
}

type statsRepository struct {
	db *sqlx.DB
}

func NewStatsRepository(db *sqlx.DB) StatsRepository {
	return &statsRepository{db: db}
}

func (r *statsRepository) UserStats(ctx context.Context, userID string) (int64, int64, error) {
	var authored int64
	if err := r.db.GetContext(ctx, &authored, `SELECT COUNT(*) FROM pull_requests WHERE author_id=$1`, userID); err != nil {
		return 0, 0, err
	}
	var assigned int64
	if err := r.db.GetContext(ctx, &assigned, `SELECT COUNT(*) FROM pr_reviewers WHERE user_id=$1`, userID); err != nil {
		return 0, 0, err
	}
	return authored, assigned, nil
}

func (r *statsRepository) Overview(ctx context.Context) (int64, int64, int64, int64, error) {
	var teams, users, prs, assignments int64
	if err := r.db.GetContext(ctx, &teams, `SELECT COUNT(*) FROM teams`); err != nil {
		return 0, 0, 0, 0, err
	}
	if err := r.db.GetContext(ctx, &users, `SELECT COUNT(*) FROM users`); err != nil {
		return 0, 0, 0, 0, err
	}
	if err := r.db.GetContext(ctx, &prs, `SELECT COUNT(*) FROM pull_requests`); err != nil {
		return 0, 0, 0, 0, err
	}
	if err := r.db.GetContext(ctx, &assignments, `SELECT COUNT(*) FROM pr_reviewers`); err != nil {
		return 0, 0, 0, 0, err
	}
	return teams, users, prs, assignments, nil
}


