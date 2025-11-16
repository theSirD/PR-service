package integration_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"

	"avito_test/internal/handler"
	"avito_test/internal/repository"
	"avito_test/internal/service"

	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func startPostgres(t *testing.T) (*tcpostgres.PostgresContainer, string, func()) {
	t.Helper()
	ctx := context.Background()
	container, err := tcpostgres.Run(ctx,
		"postgres:15-alpine",
		tcpostgres.WithDatabase("pr_service"),
		tcpostgres.WithUsername("user"),
		tcpostgres.WithPassword("password"),
	)
	if err != nil {
		t.Fatalf("failed to start postgres: %v", err)
	}
	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("conn string: %v", err)
	}
	cleanup := func() { _ = container.Terminate(ctx) }
	return container, dsn, cleanup
}

func runMigrations(t *testing.T, dsn string) {
	t.Helper()
	var db *sqlx.DB
	var err error
	deadline := time.Now().Add(60 * time.Second)
	for {
		db, err = sqlx.Open("pgx", dsn)
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			err = db.DB.PingContext(ctx)
			cancel()
			if err == nil {
				break
			}
			_ = db.Close()
		}
		if time.Now().After(deadline) {
			t.Fatalf("db not ready: %v", err)
		}
		time.Sleep(500 * time.Millisecond)
	}
	defer func() { _ = db.Close() }()

	driver, err := postgres.WithInstance(db.DB, &postgres.Config{})
	if err != nil {
		t.Fatalf("pg driver: %v", err)
	}
	wd, _ := os.Getwd()
	root := filepath.Clean(filepath.Join(wd, "..", ".."))
	srcURL := "file://" + filepath.Join(root, "migrations")
	m, err := migrate.NewWithDatabaseInstance(srcURL, "postgres", driver)
	if err != nil {
		t.Fatalf("migrate new: %v", err)
	}
	defer func() { _, _ = m.Close() }()
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		t.Fatalf("migrate up: %v", err)
	}
}

func newServer(t *testing.T, dsn string) *httptest.Server {
	t.Helper()
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	repos := repository.NewRepositories(db)
	services := service.NewServices(repos)
	h := handler.NewHTTPHandler(services)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Recoverer, middleware.Timeout(5*time.Second))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Post("/team/add", h.CreateTeam)
	r.Get("/team/get", h.GetTeam)
	r.Post("/team/deactivateMembers", h.DeactivateMembers)
	r.Post("/users/setIsActive", h.SetUserActive)
	r.Get("/users/getReview", h.GetUserReviews)
	r.Post("/pullRequest/create", h.CreatePullRequest)
	r.Post("/pullRequest/merge", h.MergePullRequest)
	r.Post("/pullRequest/reassign", h.ReassignReviewer)
	r.Get("/stats/user", h.GetUserStats)
	r.Get("/stats/overview", h.GetOverviewStats)

	return httptest.NewServer(r)
}

func stringReader(s string) *os.File {
	f, _ := os.CreateTemp("", "body-*.json")
	_, _ = f.WriteString(s)
	_, _ = f.Seek(0, 0)
	return f
}

func mustPost(t *testing.T, url, body string, want int) {
	t.Helper()
	res, err := http.Post(url, "application/json", stringReader(body)) //nolint:gosec
	if err != nil {
		t.Fatalf("post %s err: %v", url, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != want {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("post %s status=%d want=%d body=%s", url, res.StatusCode, want, string(b))
	}
}

func mustPostJSON[T any](t *testing.T, url, body string, want int) T {
	t.Helper()
	res, err := http.Post(url, "application/json", stringReader(body)) //nolint:gosec
	if err != nil {
		t.Fatalf("post %s err: %v", url, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != want {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("post %s status=%d want=%d body=%s", url, res.StatusCode, want, string(b))
	}
	var out T
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

func mustGetJSON[T any](t *testing.T, url string, want int) T {
	t.Helper()
	res, err := http.Get(url) //nolint:gosec
	if err != nil {
		t.Fatalf("get %s err: %v", url, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != want {
		b, _ := io.ReadAll(res.Body)
		t.Fatalf("get %s status=%d want=%d body=%s", url, res.StatusCode, want, string(b))
	}
	var out T
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}


