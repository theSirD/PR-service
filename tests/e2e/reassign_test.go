package e2e_test

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestReassign_Success_And_Errors_E2E(t *testing.T) {
	waitForHealth(t)

	// Team
	ts := time.Now().UnixNano()
	teamName := fmt.Sprintf("e2e-team-%d", ts)
	respTeam := doPost(t, "/team/add", bytes.NewBufferString(fmt.Sprintf(`{
		"team_name":"%s",
		"members":[
			{"user_id":"eu1","username":"A","is_active":true},
			{"user_id":"eu2","username":"B","is_active":true},
			{"user_id":"eu3","username":"C","is_active":true}
		]
	}`, teamName)), http.StatusCreated)
	defer func() { _ = respTeam.Body.Close() }()

	// Deactivate everyone except eu2 to guarantee assignment of eu2
	respA := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK)
	defer func() { _ = respA.Body.Close() }()
	prID := fmt.Sprintf("e2e-pr-2-%d", ts)
	respB := doPost(t, "/pullRequest/create", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s",
		"pull_request_name":"E2E Reassign",
		"author_id":"eu1"
	}`, prID)), http.StatusCreated)
	defer func() { _ = respB.Body.Close() }()
	// Reactivate eu3 so reassign has a candidate
	respC := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":true}`), http.StatusOK)
	defer func() { _ = respC.Body.Close() }()

	// Success
	respD := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s","old_user_id":"eu2"
	}`, prID)), http.StatusOK)
	defer func() { _ = respD.Body.Close() }()

	// NOT_ASSIGNED
	respE := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s","old_user_id":"eu1"
	}`, prID)), http.StatusConflict)
	defer func() { _ = respE.Body.Close() }()

	// NO_CANDIDATE
	respF := doPost(t, "/users/setIsActive", bytes.NewBufferString(`{"user_id":"eu3","is_active":false}`), http.StatusOK)
	defer func() { _ = respF.Body.Close() }()
	respG := doPost(t, "/pullRequest/reassign", bytes.NewBufferString(fmt.Sprintf(`{
		"pull_request_id":"%s","old_user_id":"eu2"
	}`, prID)), http.StatusConflict)
	defer func() { _ = respG.Body.Close() }()
}


