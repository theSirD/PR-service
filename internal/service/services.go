package service

import "avito_test/internal/repository"

type Services struct {
	Teams TeamService
	Users UserService
	PRs   PRService
	Stats StatsService
}

func NewServices(repos repository.Repositories) Services {
	return Services{
		Teams: NewTeamService(repos),
		Users: NewUserService(repos),
		PRs:   NewPRService(repos),
		Stats: NewStatsService(repos),
	}
}


