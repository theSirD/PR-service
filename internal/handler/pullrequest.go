package handler

import (
	"encoding/json"
	"net/http"

	"avito_test/internal/handler/dto"
	"avito_test/internal/service"
)

type PRHandler struct {
	svc service.PRService
}

func (h *HTTPHandler) CreatePullRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID     string `json:"pull_request_id"`
		Name   string `json:"pull_request_name"`
		Author string `json:"author_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	pr, err := h.PR.svc.Create(r.Context(), req.ID, req.Name, req.Author)
	if err != nil {
		writeDomainError(w, err, "failed to create pr")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"pr": dto.PullRequestFromDomain(pr)})
}

func (h *HTTPHandler) MergePullRequest(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"pull_request_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	pr, err := h.PR.svc.Merge(r.Context(), req.ID)
	if err != nil {
		writeDomainError(w, err, "failed to merge pr")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pr": dto.PullRequestFromDomain(pr)})
}

func (h *HTTPHandler) ReassignReviewer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID        string `json:"pull_request_id"`
		OldUserID string `json:"old_user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	pr, replacedBy, err := h.PR.svc.Reassign(r.Context(), req.ID, req.OldUserID)
	if err != nil {
		writeDomainError(w, err, "failed to reassign reviewer")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"pr":          dto.PullRequestFromDomain(pr),
		"replaced_by": replacedBy,
	})
}


