package handler

import "avito_test/internal/service"

type HTTPHandler struct {
	Team  TeamHandler
	User  UserHandler
	PR    PRHandler
	Stats StatsHandler
}

func NewHTTPHandler(services service.Services) *HTTPHandler {
	return &HTTPHandler{
		Team:  TeamHandler{svc: services.Teams},
		User:  UserHandler{svc: services.Users},
		PR:    PRHandler{svc: services.PRs},
		Stats: StatsHandler{svc: services.Stats},
	}
}


