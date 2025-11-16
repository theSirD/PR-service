package integration_test

import (
	"net/http"
	"testing"
)

func TestHappyPath_Create_Merge_Reassign(t *testing.T) {
	_, dsn, cleanup := startPostgres(t)
	defer cleanup()
	runMigrations(t, dsn)
	srv := newServer(t, dsn)
	defer srv.Close()

	// seed team
	body := `{"team_name":"backend","members":[
		{"user_id":"u1","username":"Alice","is_active":true},
		{"user_id":"u2","username":"Bob","is_active":true},
		{"user_id":"u3","username":"Carol","is_active":true}
	]}`
	res, err := http.Post(srv.URL+"/team/add", "application/json", stringReader(body))
	if err != nil || res.StatusCode != http.StatusCreated {
		t.Fatalf("team/add failed: %v code=%d", err, res.StatusCode)
	}
	defer func() { _ = res.Body.Close() }()

	// create PR
	prCreate := `{"pull_request_id":"pr-100","pull_request_name":"Test","author_id":"u1"}`
	res, err = http.Post(srv.URL+"/pullRequest/create", "application/json", stringReader(prCreate))
	if err != nil || res.StatusCode != http.StatusCreated {
		t.Fatalf("pr create failed: %v code=%d", err, res.StatusCode)
	}
	defer func() { _ = res.Body.Close() }()

	// merge idempotent
	prMerge := `{"pull_request_id":"pr-100"}`
	res, _ = http.Post(srv.URL+"/pullRequest/merge", "application/json", stringReader(prMerge))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("merge failed: code=%d", res.StatusCode)
	}
	defer func() { _ = res.Body.Close() }()
	res, _ = http.Post(srv.URL+"/pullRequest/merge", "application/json", stringReader(prMerge))
	if res.StatusCode != http.StatusOK {
		t.Fatalf("merge idempotent failed: code=%d", res.StatusCode)
	}
	defer func() { _ = res.Body.Close() }()

	// reassign after merge -> 409
	reassign := `{"pull_request_id":"pr-100","old_user_id":"u2"}`
	res, _ = http.Post(srv.URL+"/pullRequest/reassign", "application/json", stringReader(reassign))
	if res.StatusCode != http.StatusConflict {
		t.Fatalf("reassign on merged should be 409, got %d", res.StatusCode)
	}
	defer func() { _ = res.Body.Close() }()
}


