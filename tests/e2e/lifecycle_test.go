package e2e_test

import (
	"bytes"
	"net/http"
	"testing"
)

type prResp struct {
	PR struct {
		ID        string   `json:"pull_request_id"`
		Status    string   `json:"status"`
		Reviewers []string `json:"assigned_reviewers"`
	} `json:"pr"`
}

func TestLifecycle_Create_Assign_Merge_ReassignForbidden(t *testing.T) {
	waitForHealth(t)

	// Create team
	doPost(t, "/team/add", bytes.NewBufferString(`{
		"team_name":"e2e-backend",
		"members":[
			{"user_id":"e2e-u1","username":"A","is_active":true},
			{"user_id":"e2e-u2","username":"B","is_active":true},
			{"user_id":"e2e-u3","username":"C","is_active":false}
		]
	}`), http.StatusCreated).Body.Close()

	// Create PR -> auto-assign up to 2 reviewers (only e2e-u2 active)
	r := doPost(t, "/pullRequest/create", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-1",
		"pull_request_name":"E2E",
		"author_id":"e2e-u1"
	}`), http.StatusCreated)
	pr := decodeJSON[prResp](t, r)
	if pr.PR.Status != "OPEN" {
		t.Fatalf("expected OPEN, got %s", pr.PR.Status)
	}
	if len(pr.PR.Reviewers) == 0 {
		t.Fatalf("expected >=1 reviewer, got 0")
	}

	// Merge (idempotent)
	doPost(t, "/pullRequest/merge", bytes.NewBufferString(`{"pull_request_id":"e2e-pr-1"}`), http.StatusOK).Body.Close()
	doPost(t, "/pullRequest/merge", bytes.NewBufferString(`{"pull_request_id":"e2e-pr-1"}`), http.StatusOK).Body.Close()

	// Reassign must be forbidden on MERGED
	resp := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-1","old_user_id":"e2e-u2"
	}`), http.StatusConflict)
	resp.Body.Close()
}


