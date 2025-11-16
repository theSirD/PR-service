package service

import (
	"context"

	"avito_test/internal/domain"
	"avito_test/internal/repository"
)

// UserService handles user activation and reviewer-related queries and operations.
type UserService interface {
	// SetActive toggles user's active flag and returns the updated user.
	SetActive(ctx context.Context, userID string, isActive bool) (domain.User, error)
	// GetUserReviews lists PRs where the user is assigned as a reviewer (short view).
	GetUserReviews(ctx context.Context, userID string) ([]domain.PullRequest, error)
	// BulkDeactivate deactivates all active members of a team and safely reassigns open PRs; returns number of reassigned reviewers.
	BulkDeactivate(ctx context.Context, teamName string) (int, error)
}

type userService struct {
	repos repository.Repositories
}

func NewUserService(repos repository.Repositories) UserService {
	return &userService{repos: repos}
}

func (s *userService) SetActive(ctx context.Context, userID string, isActive bool) (domain.User, error) {
	if err := s.repos.Users.SetActive(ctx, userID, isActive); err != nil {
		return domain.User{}, err
	}
	row, err := s.repos.Users.GetByID(ctx, userID)
	if err != nil {
		return domain.User{}, err
	}
	return domain.User{
		ID:       row.UserID,
		Username: row.Username,
		TeamName: row.TeamName,
		IsActive: row.IsActive,
	}, nil
}

func (s *userService) GetUserReviews(ctx context.Context, userID string) ([]domain.PullRequest, error) {
	prs, err := s.repos.PRs.ListReviewedByUser(ctx, userID)
	if err != nil {
		return nil, err
	}
	out := make([]domain.PullRequest, 0, len(prs))
	for _, r := range prs {
		out = append(out, domain.PullRequest{
			ID:       r.ID,
			Name:     r.Name,
			AuthorID: r.AuthorID,
			Status:   r.Status,
		})
	}
	return out, nil
}

// BulkDeactivate deactivates all active users in a team and tries to safely reassign open PRs.
func (s *userService) BulkDeactivate(ctx context.Context, teamName string) (int, error) {
	deactivated, err := s.repos.Teams.BulkDeactivateByTeam(ctx, teamName)
	if err != nil {
		return 0, err
	}
	if len(deactivated) == 0 {
		return 0, nil
	}
	prToDeactivated, err := s.repos.PRs.ListOpenWithReviewers(ctx, deactivated)
	if err != nil {
		return 0, err
	}
	updated := 0
	for prID, list := range prToDeactivated {
		author, err := s.repos.PRs.GetAuthorID(ctx, prID)
		if err != nil {
			continue
		}
		current, err := s.repos.PRs.ListReviewerIDs(ctx, prID)
		if err != nil {
			continue
		}
		for _, old := range list {
			_ = s.repos.PRs.RemoveReviewer(ctx, prID, old)
			exclude := append([]string{}, current...)
			exclude = append(exclude, author)
			tName, err := s.repos.Users.GetTeamName(ctx, old)
			if err != nil {
				continue
			}
			cands, err := s.repos.Teams.GetActiveMembersExcludingList(ctx, tName, exclude)
			if err != nil || len(cands) == 0 {
				continue
			}
			newID := cands[randomIndex(len(cands))].UserID
			if err := s.repos.PRs.AddReviewer(ctx, prID, newID); err == nil {
				current = append(current, newID)
				updated++
			}
		}
	}
	return updated, nil
}


