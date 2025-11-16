package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/jmoiron/sqlx"
)

// PRRepository exposes persistence operations for pull requests and reviewer assignments.
type PRRepository interface {
	// Exists checks if PR with given id exists.
	Exists(ctx context.Context, id string) (bool, error)
	// Create inserts a new PR in OPEN status.
	Create(ctx context.Context, id, name, authorID string) error
	// GetByID fetches a PR row by id.
	GetByID(ctx context.Context, id string) (PRRow, error)
	// MarkMerged updates PR status to MERGED and sets merged_at.
	MarkMerged(ctx context.Context, id string, t time.Time) error
	// ListReviewerIDs returns assigned reviewer user IDs for PR.
	ListReviewerIDs(ctx context.Context, id string) ([]string, error)
	// ReplaceReviewerIDs replaces assigned reviewers atomically.
	ReplaceReviewerIDs(ctx context.Context, id string, reviewers []string) error
	AddReviewer(ctx context.Context, id, userID string) error
	RemoveReviewer(ctx context.Context, id, userID string) error
	IsReviewerAssigned(ctx context.Context, id, userID string) (bool, error)
	// ListReviewedByUser returns PRs where user is reviewer (short view).
	ListReviewedByUser(ctx context.Context, userID string) ([]PRShortRow, error)
	// ListOpenWithReviewers returns open PRs that have any reviewer from list.
	ListOpenWithReviewers(ctx context.Context, reviewerIDs []string) (map[string][]string, error)
	// GetAuthorID returns author_id of given PR.
	GetAuthorID(ctx context.Context, prID string) (string, error)
}

type prRepository struct {
	db *sqlx.DB
}

type PRRow struct {
	ID       string         `db:"pull_request_id"`
	Name     string         `db:"pull_request_name"`
	AuthorID string         `db:"author_id"`
	Status   string         `db:"status"`
	Created  time.Time      `db:"created_at"`
	MergedAt sql.NullTime   `db:"merged_at"`
}

type PRShortRow struct {
	ID       string `db:"pull_request_id"`
	Name     string `db:"pull_request_name"`
	AuthorID string `db:"author_id"`
	Status   string `db:"status"`
}

func NewPRRepository(db *sqlx.DB) PRRepository {
	return &prRepository{db: db}
}

func (r *prRepository) Exists(ctx context.Context, id string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM pull_requests WHERE pull_request_id=$1)`, id)
	return exists, err
}

func (r *prRepository) Create(ctx context.Context, id, name, authorID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pull_requests (pull_request_id, pull_request_name, author_id, status)
		VALUES ($1, $2, $3, 'OPEN')
	`, id, name, authorID)
	return err
}

func (r *prRepository) GetByID(ctx context.Context, id string) (PRRow, error) {
	var row PRRow
	err := r.db.GetContext(ctx, &row, `
		SELECT pull_request_id, pull_request_name, author_id, status, created_at, merged_at
		FROM pull_requests
		WHERE pull_request_id=$1
	`, id)
	return row, err
}

func (r *prRepository) MarkMerged(ctx context.Context, id string, t time.Time) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE pull_requests
		SET status='MERGED', merged_at=$2
		WHERE pull_request_id=$1 AND status='OPEN'
	`, id, t)
	return err
}

func (r *prRepository) ListReviewerIDs(ctx context.Context, id string) ([]string, error) {
	res := []string{}
	err := r.db.SelectContext(ctx, &res, `
		SELECT user_id FROM pr_reviewers WHERE pull_request_id=$1 ORDER BY user_id ASC
	`, id)
	return res, err
}

func (r *prRepository) ReplaceReviewerIDs(ctx context.Context, id string, reviewers []string) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()

	if _, err := tx.ExecContext(ctx, `DELETE FROM pr_reviewers WHERE pull_request_id=$1`, id); err != nil {
		return err
	}
	for _, uid := range reviewers {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO pr_reviewers (pull_request_id, user_id) VALUES ($1, $2)
		`, id, uid); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *prRepository) AddReviewer(ctx context.Context, id, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		INSERT INTO pr_reviewers (pull_request_id, user_id) VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, id, userID)
	return err
}

func (r *prRepository) RemoveReviewer(ctx context.Context, id, userID string) error {
	_, err := r.db.ExecContext(ctx, `
		DELETE FROM pr_reviewers WHERE pull_request_id=$1 AND user_id=$2
	`, id, userID)
	return err
}

func (r *prRepository) IsReviewerAssigned(ctx context.Context, id, userID string) (bool, error) {
	var exists bool
	err := r.db.GetContext(ctx, &exists, `
		SELECT EXISTS(
			SELECT 1 FROM pr_reviewers WHERE pull_request_id=$1 AND user_id=$2
		)
	`, id, userID)
	return exists, err
}

func (r *prRepository) ListReviewedByUser(ctx context.Context, userID string) ([]PRShortRow, error) {
	rows := []PRShortRow{}
	err := r.db.SelectContext(ctx, &rows, `
		SELECT pr.pull_request_id, pr.pull_request_name, pr.author_id, pr.status
		FROM pull_requests pr
		JOIN pr_reviewers rev ON rev.pull_request_id = pr.pull_request_id
		WHERE rev.user_id = $1
		ORDER BY pr.created_at DESC
	`, userID)
	return rows, err
}

func (r *prRepository) ListOpenWithReviewers(ctx context.Context, reviewerIDs []string) (map[string][]string, error) {
	if len(reviewerIDs) == 0 {
		return map[string][]string{}, nil
	}
	query, args, err := sqlx.In(`
		SELECT pr.pull_request_id, rev.user_id
		FROM pull_requests pr
		JOIN pr_reviewers rev ON pr.pull_request_id = rev.pull_request_id
		WHERE pr.status='OPEN' AND rev.user_id IN (?)
	`, reviewerIDs)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	type row struct {
		PRID   string `db:"pull_request_id"`
		UserID string `db:"user_id"`
	}
	var rows []row
	if err := r.db.SelectContext(ctx, &rows, query, args...); err != nil {
		return nil, err
	}
	result := map[string][]string{}
	for _, r1 := range rows {
		result[r1.PRID] = append(result[r1.PRID], r1.UserID)
	}
	return result, nil
}

func (r *prRepository) GetAuthorID(ctx context.Context, prID string) (string, error) {
	var author string
	if err := r.db.GetContext(ctx, &author, `SELECT author_id FROM pull_requests WHERE pull_request_id=$1`, prID); err != nil {
		return "", err
	}
	return author, nil
}


