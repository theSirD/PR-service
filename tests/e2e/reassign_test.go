package e2e_test

import (
	"bytes"
	"net/http"
	"testing"
)

func TestReassign_Success_And_Errors_E2E(t *testing.T) {
	waitForHealth(t)

	// Team
	doPost(t, "/team/add", bytes.NewBufferString(`{
		"team_name":"e2e-team",
		"members":[
			{"user_id":"eu1","username":"A","is_active":true},
			{"user_id":"eu2","username":"B","is_active":true},
			{"user_id":"eu3","username":"C","is_active":true}
		]
	}`), http.StatusCreated).Body.Close()

	// Deactivate everyone except eu2 to guarantee assignment of eu2
	doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK).Body.Close()
	doPost(t, "/pullRequest/create", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2",
		"pull_request_name":"E2E Reassign",
		"author_id":"eu1"
	}`), http.StatusCreated).Body.Close()
	// Reactivate eu3 so reassign has a candidate
	doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":true}`), http.StatusOK).Body.Close()

	// Success
	doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu2"
	}`), http.StatusOK).Body.Close()

	// NOT_ASSIGNED
	doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu1"
	}`), http.StatusConflict).Body.Close()

	// NO_CANDIDATE
	doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK).Body.Close()
	doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu2"
	}`), http.StatusConflict).Body.Close()
}


