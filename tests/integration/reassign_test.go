package integration_test

import (
	"net/http"
	"testing"
)

func TestReassign_Success_And_Errors(t *testing.T) {
	_, dsn, cleanup := startPostgres(t)
	defer cleanup()
	runMigrations(t, dsn)
	srv := newServer(t, dsn)
	defer srv.Close()

	// team with 4 users
	mustPost(t, srv.URL+"/team/add", `{"team_name":"teamx","members":[
		{"user_id":"x1","username":"A","is_active":true},
		{"user_id":"x2","username":"B","is_active":true},
		{"user_id":"x3","username":"C","is_active":true},
		{"user_id":"x4","username":"D","is_active":true}]}`, http.StatusCreated)

	// Temporarily deactivate everyone except x2 to guarantee x2 is assigned
	mustPost(t, srv.URL+"/users/setIsActive", `{"user_id":"x3","is_active":false}`, http.StatusOK)
	mustPost(t, srv.URL+"/users/setIsActive", `{"user_id":"x4","is_active":false}`, http.StatusOK)
	// create PR by x1 -> only candidate is x2
	_ = mustPostJSON[prResponse](t, srv.URL+"/pullRequest/create", `{"pull_request_id":"prx","pull_request_name":"X","author_id":"x1"}`, http.StatusCreated)
	// Reactivate exactly one more candidate (x3) so reassign has 1 replacement
	mustPost(t, srv.URL+"/users/setIsActive", `{"user_id":"x3","is_active":true}`, http.StatusOK)

	// success: reassign x2 (now x3 is available)
	mustPost(t, srv.URL+"/pullRequest/reassign", `{"pull_request_id":"prx","old_user_id":"x2"}`, http.StatusOK)

	// NOT_ASSIGNED: user not a reviewer
	mustPost(t, srv.URL+"/pullRequest/reassign", `{"pull_request_id":"prx","old_user_id":"x1"}`, http.StatusConflict)

	// NO_CANDIDATE: deactivate all except old (x2)
	mustPost(t, srv.URL+"/users/setIsActive", `{"user_id":"x3","is_active":false}`, http.StatusOK) // leave no other active
	mustPost(t, srv.URL+"/pullRequest/reassign", `{"pull_request_id":"prx","old_user_id":"x2"}`, http.StatusConflict)

	// PR_MERGED
	mustPost(t, srv.URL+"/pullRequest/merge", `{"pull_request_id":"prx"}`, http.StatusOK)
	mustPost(t, srv.URL+"/pullRequest/reassign", `{"pull_request_id":"prx","old_user_id":"x2"}`, http.StatusConflict)
}


