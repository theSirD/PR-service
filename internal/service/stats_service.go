package service

import (
	"context"

	"avito_test/internal/repository"
)

type StatsService interface {
	UserStats(ctx context.Context, userID string) (int64, int64, error)
	Overview(ctx context.Context) (int64, int64, int64, int64, error)
}

type statsService struct {
	repos repository.Repositories
}

func NewStatsService(repos repository.Repositories) StatsService {
	return &statsService{repos: repos}
}

func (s *statsService) UserStats(ctx context.Context, userID string) (int64, int64, error) {
	return s.repos.Stats.UserStats(ctx, userID)
}

func (s *statsService) Overview(ctx context.Context) (int64, int64, int64, int64, error) {
	return s.repos.Stats.Overview(ctx)
}


