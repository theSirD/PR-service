package handler

import (
	"encoding/json"
	"net/http"

	"avito_test/internal/handler/dto"
	"avito_test/internal/service"
)

type UserHandler struct {
	svc service.UserService
}

func (h *HTTPHandler) SetUserActive(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UserID   string `json:"user_id"`
		IsActive bool   `json:"is_active"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	user, err := h.User.svc.SetActive(r.Context(), req.UserID, req.IsActive)
	if err != nil {
		writeDomainError(w, err, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"user": dto.UserFromDomain(user)})
}

func (h *HTTPHandler) GetUserReviews(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "user_id is required"})
		return
	}
	prs, err := h.User.svc.GetUserReviews(r.Context(), userID)
	if err != nil {
		writeDomainError(w, err, "failed to get reviews")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"user_id":       userID,
		"pull_requests": dto.PullRequestShortList(prs),
	})
}


