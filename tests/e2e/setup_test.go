package e2e_test

import (
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

var baseURL = func() string {
	if v := os.Getenv("E2E_BASE_URL"); v != "" {
		return v
	}
	return "http://localhost:8080"
}()

func waitForHealth(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		resp, err := http.Get(baseURL + "/health")
		if err == nil && resp.StatusCode == http.StatusOK {
			resp.Body.Close()
			return
		}
		if resp != nil {
			resp.Body.Close()
		}
		if time.Now().After(deadline) {
			t.Fatalf("health not ready: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func doPost(t *testing.T, path string, body io.Reader, want int) *http.Response {
	t.Helper()
	resp, err := http.Post(baseURL+path, "application/json", body)
	if err != nil {
		t.Fatalf("POST %s err: %v", path, err)
	}
	if resp.StatusCode != want {
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		t.Fatalf("POST %s status=%d want=%d body=%s", path, resp.StatusCode, want, string(b))
	}
	return resp
}

func doGet(t *testing.T, path string, want int) *http.Response {
	t.Helper()
	resp, err := http.Get(baseURL + path)
	if err != nil {
		t.Fatalf("GET %s err: %v", path, err)
	}
	if resp.StatusCode != want {
		b, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		t.Fatalf("GET %s status=%d want=%d body=%s", path, resp.StatusCode, want, string(b))
	}
	return resp
}

func decodeJSON[T any](t *testing.T, r *http.Response) T {
	t.Helper()
	defer r.Body.Close()
	var out T
	if err := json.NewDecoder(r.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}


