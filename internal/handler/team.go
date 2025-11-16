package handler

import (
	"encoding/json"
	"net/http"

	"avito_test/internal/handler/dto"
	"avito_test/internal/service"
)

type TeamHandler struct {
	svc service.TeamService
}

func (h *HTTPHandler) CreateTeam(w http.ResponseWriter, r *http.Request) {
	var req dto.Team
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	team, err := h.Team.svc.CreateTeam(r.Context(), dto.TeamToDomain(req))
	if err != nil {
		writeDomainError(w, err, "failed to create team")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"team": dto.TeamFromDomain(team)})
}

func (h *HTTPHandler) GetTeam(w http.ResponseWriter, r *http.Request) {
	teamName := r.URL.Query().Get("team_name")
	if teamName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "team_name is required"})
		return
	}
	team, err := h.Team.svc.GetTeam(r.Context(), teamName)
	if err != nil {
		writeDomainError(w, err, "team not found")
		return
	}
	writeJSON(w, http.StatusOK, dto.TeamFromDomain(team))
}

// BONUS: POST /team/deactivateMembers
func (h *HTTPHandler) DeactivateMembers(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TeamName string `json:"team_name"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.TeamName == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "team_name is required"})
		return
	}
	updated, err := h.User.svc.BulkDeactivate(r.Context(), req.TeamName)
	if err != nil {
		writeDomainError(w, err, "failed to deactivate members")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"team_name":             req.TeamName,
		"reassigned_review_cnt": updated,
	})
}


