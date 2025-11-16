package handler

import (
	"net/http"

	"avito_test/internal/service"
)

type StatsHandler struct {
	svc service.StatsService
}

func (h *HTTPHandler) GetUserStats(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
		return
	}
	authored, assigned, err := h.Stats.svc.UserStats(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err, "failed to get stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":         userID,
		"authored_count":  authored,
		"assigned_count":  assigned,
	})
}

func (h *HTTPHandler) GetOverviewStats(w http.ResponseWriter, r *http.Request) {
	teams, users, prs, assignments, err := h.Stats.svc.Overview(r.Context())
	if err != nil {
		writeDomainError(w, err, "failed to get stats")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"teams":       teams,
		"users":       users,
		"pullRequests": prs,
		"assignments": assignments,
	})
}


