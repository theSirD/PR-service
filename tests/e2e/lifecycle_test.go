package e2e_test

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
	"time"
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
	ts := time.Now().UnixNano()
	teamName := fmt.Sprintf("e2e-backend-%d", ts)
	respTeam := doPost(t, "/team/add", bytes.NewBufferString(fmt.Sprintf(`{
		"team_name":"%s",
		"members":[
			{"user_id":"e2e-u1","username":"A","is_active":true},
			{"user_id":"e2e-u2","username":"B","is_active":true},
			{"user_id":"e2e-u3","username":"C","is_active":false}
		]
	}`, teamName)), http.StatusCreated)
	defer func() { _ = respTeam.Body.Close() }()

	// Create PR -> auto-assign up to 2 reviewers (only e2e-u2 active)
	prID := fmt.Sprintf("e2e-pr-1-%d", ts)
	r := doPost(t, "/pullRequest/create", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s",
		"pull_request_name":"E2E",
		"author_id":"e2e-u1"
	}`, prID)), http.StatusCreated)
	defer func() { _ = r.Body.Close() }()
	pr := decodeJSON[prResp](t, r)
	if pr.PR.Status != "OPEN" {
		t.Fatalf("expected OPEN, got %s", pr.PR.Status)
	}
	if len(pr.PR.Reviewers) == 0 {
		t.Fatalf("expected >=1 reviewer, got 0")
	}

	// Merge (idempotent)
	resp1 := doPost(t, "/pullRequest/merge", bytes.NewBufferString(fmt.Sprintf(`{"pull_request_id":"%s"}`, prID)), http.StatusOK)
	defer func() { _ = resp1.Body.Close() }()
	resp2 := doPost(t, "/pullRequest/merge", bytes.NewBufferString(fmt.Sprintf(`{"pull_request_id":"%s"}`, prID)), http.StatusOK)
	defer func() { _ = resp2.Body.Close() }()

	// Reassign must be forbidden on MERGED
	resp := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s","old_user_id":"e2e-u2"
	}`, prID)), http.StatusConflict)
	defer func() { _ = resp.Body.Close() }()
}


