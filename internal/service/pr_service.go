package service

import (
	"context"
	"crypto/rand"
	"math/big"
	"time"

	"avito_test/internal/domain"
	"avito_test/internal/repository"
)

// PRService implements the PR lifecycle: create, idempotent merge, and reviewer reassign.
type PRService interface {
	// Create creates a new PR in OPEN status and auto-assigns up to two active reviewers from author's team.
	Create(ctx context.Context, id, name, authorID string) (domain.PullRequest, error)
	// Merge marks PR as MERGED (idempotent); returns the latest state.
	Merge(ctx context.Context, id string) (domain.PullRequest, error)
	// Reassign replaces a specific reviewer with a random active member from that reviewer's team; returns PR and new reviewer ID.
	Reassign(ctx context.Context, id, oldUserID string) (domain.PullRequest, string, error)
}

type prService struct {
	repos repository.Repositories
}

func NewPRService(repos repository.Repositories) PRService {
	return &prService{repos: repos}
}

func (s *prService) Create(ctx context.Context, id, name, authorID string) (domain.PullRequest, error) {
	exists, err := s.repos.PRs.Exists(ctx, id)
	if err != nil {
		return domain.PullRequest{}, err
	}
	if exists {
		return domain.PullRequest{}, domain.ErrPRExists
	}
	author, err := s.repos.Users.GetByID(ctx, authorID)
	if err != nil {
		return domain.PullRequest{}, domain.ErrNotFound
	}
	candidates, err := s.repos.Teams.GetActiveMembersExcept(ctx, author.TeamName, authorID)
	if err != nil {
		return domain.PullRequest{}, err
	}
	selected := pickRandom(candidates, 2)

	if err := s.repos.PRs.Create(ctx, id, name, authorID); err != nil {
		return domain.PullRequest{}, err
	}
	for _, c := range selected {
		if err := s.repos.PRs.AddReviewer(ctx, id, c.UserID); err != nil {
			return domain.PullRequest{}, err
		}
	}
	return s.loadPR(ctx, id)
}

func (s *prService) Merge(ctx context.Context, id string) (domain.PullRequest, error) {
	pr, err := s.repos.PRs.GetByID(ctx, id)
	if err != nil {
		return domain.PullRequest{}, domain.ErrNotFound
	}
	if pr.Status == "MERGED" {
		return s.loadPR(ctx, id)
	}
	if err := s.repos.PRs.MarkMerged(ctx, id, time.Now().UTC()); err != nil {
		return domain.PullRequest{}, err
	}
	return s.loadPR(ctx, id)
}

func (s *prService) Reassign(ctx context.Context, id, oldUserID string) (domain.PullRequest, string, error) {
	pr, err := s.repos.PRs.GetByID(ctx, id)
	if err != nil {
		return domain.PullRequest{}, "", domain.ErrNotFound
	}
	if pr.Status == "MERGED" {
		return domain.PullRequest{}, "", domain.ErrPRMerged
	}
	assigned, err := s.repos.PRs.IsReviewerAssigned(ctx, id, oldUserID)
	if err != nil {
		return domain.PullRequest{}, "", err
	}
	if !assigned {
		return domain.PullRequest{}, "", domain.ErrNotAssigned
	}

	teamName, err := s.repos.Users.GetTeamName(ctx, oldUserID)
	if err != nil {
		return domain.PullRequest{}, "", domain.ErrNotFound
	}
	current, err := s.repos.PRs.ListReviewerIDs(ctx, id)
	if err != nil {
		return domain.PullRequest{}, "", err
	}
	exclude := append(append([]string{}, current...), pr.AuthorID)
	candidates, err := s.repos.Teams.GetActiveMembersExcludingList(ctx, teamName, exclude)
	if err != nil {
		return domain.PullRequest{}, "", err
	}
	if len(candidates) == 0 {
		return domain.PullRequest{}, "", domain.ErrNoCandidate
	}
	newReviewer := candidates[randomIndex(len(candidates))].UserID
	if err := s.repos.PRs.RemoveReviewer(ctx, id, oldUserID); err != nil {
		return domain.PullRequest{}, "", err
	}
	if err := s.repos.PRs.AddReviewer(ctx, id, newReviewer); err != nil {
		return domain.PullRequest{}, "", err
	}
	prOut, err := s.loadPR(ctx, id)
	return prOut, newReviewer, err
}

func (s *prService) loadPR(ctx context.Context, id string) (domain.PullRequest, error) {
	row, err := s.repos.PRs.GetByID(ctx, id)
	if err != nil {
		return domain.PullRequest{}, err
	}
	revs, err := s.repos.PRs.ListReviewerIDs(ctx, id)
	if err != nil {
		return domain.PullRequest{}, err
	}
	var mergedAt *time.Time
	if row.MergedAt.Valid {
		mergedAt = &row.MergedAt.Time
	}
	created := row.Created
	return domain.PullRequest{
		ID:                row.ID,
		Name:              row.Name,
		AuthorID:          row.AuthorID,
		Status:            row.Status,
		AssignedReviewers: revs,
		CreatedAt:         &created,
		MergedAt:          mergedAt,
	}, nil
}

func pickRandom(candidates []repository.UserRow, limit int) []repository.UserRow {
	if len(candidates) <= limit {
		return candidates
	}
	selected := make([]repository.UserRow, 0, limit)
	used := map[int]struct{}{}
	for len(selected) < limit {
		i := randomIndex(len(candidates))
		if _, ok := used[i]; ok {
			continue
		}
		used[i] = struct{}{}
		selected = append(selected, candidates[i])
	}
	return selected
}

func randomIndex(n int) int {
	if n <= 1 {
		return 0
	}
	max := big.NewInt(int64(n))
	v, err := rand.Int(rand.Reader, max)
	if err != nil {
		// Fallback (should not happen)
		return int(time.Now().UnixNano() % int64(n))
	}
	return int(v.Int64())
}


