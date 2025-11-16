package service

import (
	"context"
	"database/sql"
	"errors"

	"avito_test/internal/domain"
	"avito_test/internal/repository"
)

// TeamService encapsulates team creation and retrieval use cases.
type TeamService interface {
	// CreateTeam creates a team and upserts provided members; returns the created team with members.
	CreateTeam(ctx context.Context, team domain.Team) (domain.Team, error)
	// GetTeam loads team by name with its members; returns ErrNotFound if team does not exist.
	GetTeam(ctx context.Context, teamName string) (domain.Team, error)
}

type teamService struct {
	repos repository.Repositories
}

func NewTeamService(repos repository.Repositories) TeamService {
	return &teamService{repos: repos}
}

func (s *teamService) CreateTeam(ctx context.Context, team domain.Team) (domain.Team, error) {
	exists, err := s.repos.Teams.TeamExists(ctx, team.Name)
	if err != nil {
		return domain.Team{}, err
	}
	if exists {
		return domain.Team{}, domain.ErrTeamExists
	}
	if err := s.repos.Teams.CreateTeam(ctx, team.Name); err != nil {
		return domain.Team{}, err
	}
	for _, m := range team.Members {
		member := m
		if member.TeamName == "" {
			member.TeamName = team.Name
		}
		if err := s.repos.Users.UpsertUser(ctx, member.ID, member.Username, member.TeamName, member.IsActive); err != nil {
			return domain.Team{}, err
		}
	}
	return s.GetTeam(ctx, team.Name)
}

func (s *teamService) GetTeam(ctx context.Context, teamName string) (domain.Team, error) {
	exists, err := s.repos.Teams.TeamExists(ctx, teamName)
	if err != nil {
		return domain.Team{}, err
	}
	if !exists {
		return domain.Team{}, domain.ErrNotFound
	}
	rows, err := s.repos.Teams.GetTeamMembers(ctx, teamName)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return domain.Team{Name: teamName, Members: []domain.User{}}, nil
		}
		return domain.Team{}, err
	}
	members := make([]domain.User, 0, len(rows))
	for _, r := range rows {
		members = append(members, domain.User{
			ID:       r.UserID,
			Username: r.Username,
			TeamName: teamName,
			IsActive: r.IsActive,
		})
	}
	return domain.Team{Name: teamName, Members: members}, nil
}


