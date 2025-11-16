package integration_test

import (
	"net/http"
	"testing"
)

type prResponse struct {
	PR struct {
		ID        string   `json:"pull_request_id"`
		Name      string   `json:"pull_request_name"`
		AuthorID  string   `json:"author_id"`
		Status    string   `json:"status"`
		Reviewers []string `json:"assigned_reviewers"`
	} `json:"pr"`
}

func TestAutoAssign_Edges(t *testing.T) {
	_, dsn, cleanup := startPostgres(t)
	defer cleanup()
	runMigrations(t, dsn)
	srv := newServer(t, dsn)
	defer srv.Close()

	// solo -> 0
	mustPost(t, srv.URL+"/team/add", `{"team_name":"solo","members":[{"user_id":"s1","username":"Solo","is_active":true}]}`, http.StatusCreated)
	resp := mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prs","pull_request_name":"solo","author_id":"s1"}`, http.StatusCreated)
	if n := len(resp.PR.Reviewers); n != 0 {
		t.Fatalf("expected 0 reviewers, got %d", n)
	}

	// duo -> 1
	mustPost(t, srv.URL+"/team/add", `{"team_name":"duo","members":[
		{"user_id":"d1","username":"A","is_active":true},
		{"user_id":"d2","username":"B","is_active":true}]}`, http.StatusCreated)
	resp = mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prd","pull_request_name":"duo","author_id":"d1"}`, http.StatusCreated)
	if n := len(resp.PR.Reviewers); n != 1 {
		t.Fatalf("expected 1 reviewer, got %d", n)
	}

	// trio -> 2
	mustPost(t, srv.URL+"/team/add", `{"team_name":"trio","members":[
		{"user_id":"t1","username":"A","is_active":true},
		{"user_id":"t2","username":"B","is_active":true},
		{"user_id":"t3","username":"C","is_active":true}]}`, http.StatusCreated)
	resp = mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prt","pull_request_name":"trio","author_id":"t1"}`, http.StatusCreated)
	if n := len(resp.PR.Reviewers); n != 2 {
		t.Fatalf("expected 2 reviewers, got %d", n)
	}
}


