package handler

import (
	"errors"
	"net/http"

	"avito_test/internal/domain"
)

type errorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func writeDomainError(w http.ResponseWriter, err error, fallbackMsg string) {
	body := errorBody{}
	body.Error.Message = fallbackMsg
	status := http.StatusInternalServerError

	switch {
	case errors.Is(err, domain.ErrTeamExists):
		body.Error.Code = "TEAM_EXISTS"
		status = http.StatusBadRequest
	case errors.Is(err, domain.ErrPRExists):
		body.Error.Code = "PR_EXISTS"
		status = http.StatusConflict
	case errors.Is(err, domain.ErrPRMerged):
		body.Error.Code = "PR_MERGED"
		status = http.StatusConflict
	case errors.Is(err, domain.ErrNotAssigned):
		body.Error.Code = "NOT_ASSIGNED"
		status = http.StatusConflict
	case errors.Is(err, domain.ErrNoCandidate):
		body.Error.Code = "NO_CANDIDATE"
		status = http.StatusConflict
	case errors.Is(err, domain.ErrNotFound):
		body.Error.Code = "NOT_FOUND"
		status = http.StatusNotFound
	default:
		body.Error.Code = "INTERNAL"
	}
	writeJSON(w, status, body)
}


