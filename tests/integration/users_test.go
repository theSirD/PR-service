package integration_test

import (
	"net/http"
	"testing"
)

type reviewsResponse struct {
	PullRequests []struct {
		ID string `json:"pull_request_id"`
	} `json:"pull_requests"`
}

func TestUsersGetReview_And_SetIsActive(t *testing.T) {
	_, dsn, cleanup := startPostgres(t)
	defer cleanup()
	runMigrations(t, dsn)
	srv := newServer(t, dsn)
	defer srv.Close()

	// team: author a1, reviewer a2
	mustPost(t, srv.URL+"/team/add", `{"team_name":"getr","members":[
		{"user_id":"a1","username":"A1","is_active":true},
		{"user_id":"a2","username":"A2","is_active":true}]}`, http.StatusCreated)
	_ = mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prg","pull_request_name":"G","author_id":"a1"}`, http.StatusCreated)

	// get reviews for a2
	resp := mustGetJSON[reviewsResponse](t, srv.URL+"/users/getReview?user_id=a2", http.StatusOK)
	if len(resp.PullRequests) == 0 {
		t.Fatalf("expected at least 1 review")
	}
	// deactivate a2, new PR shouldn't assign a2
	mustPost(t, srv.URL+"/users/setIsActive", `{"user_id":"a2","is_active":false}`, http.StatusOK)
	r2 := mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prg2","pull_request_name":"G2","author_id":"a1"}`, http.StatusCreated)
	for _, r := range r2.PR.Reviewers {
		if r == "a2" {
			t.Fatalf("a2 must not be assigned when inactive")
		}
	}
}


