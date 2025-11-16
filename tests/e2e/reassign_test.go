package e2e_test

import (
	"bytes"
	"net/http"
	"testing"
)

func TestReassign_Success_And_Errors_E2E(t *testing.T) {
	waitForHealth(t)

	// Team
	respTeam := doPost(t, "/team/add", bytes.NewBufferString(`{
		"team_name":"e2e-team",
		"members":[
			{"user_id":"eu1","username":"A","is_active":true},
			{"user_id":"eu2","username":"B","is_active":true},
			{"user_id":"eu3","username":"C","is_active":true}
		]
	}`), http.StatusCreated)
	defer func() { _ = respTeam.Body.Close() }()

	// Deactivate everyone except eu2 to guarantee assignment of eu2
	respA := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK)
	defer func() { _ = respA.Body.Close() }()
	respB := doPost(t, "/pullRequest/create", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2",
		"pull_request_name":"E2E Reassign",
		"author_id":"eu1"
	}`), http.StatusCreated)
	defer func() { _ = respB.Body.Close() }()
	// Reactivate eu3 so reassign has a candidate
	respC := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":true}`), http.StatusOK)
	defer func() { _ = respC.Body.Close() }()

	// Success
	respD := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu2"
	}`), http.StatusOK)
	defer func() { _ = respD.Body.Close() }()

	// NOT_ASSIGNED
	respE := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu1"
	}`), http.StatusConflict)
	defer func() { _ = respE.Body.Close() }()

	// NO_CANDIDATE
	respF := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK)
	defer func() { _ = respF.Body.Close() }()
	respG := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(`{
		"pull_request_id":"e2e-pr-2","old_user_id":"eu2"
	}`), http.StatusConflict)
	defer func() { _ = respG.Body.Close() }()
}


