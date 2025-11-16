package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"avito_test/internal/config"
	"avito_test/internal/handler"
	"avito_test/internal/repository"
	"avito_test/internal/service"
)

func main() {
	cfg := config.LoadFromEnv()

	db, err := sqlx.Open("pgx", cfg.PostgresDSN())
	if err != nil {
		log.Fatalf("failed to open db: %v", err)
	}
	db.SetMaxOpenConns(cfg.DBMaxOpenConns)
	db.SetMaxIdleConns(cfg.DBMaxIdleConns)
	db.SetConnMaxLifetime(cfg.DBConnMaxLifetime())

	if err := pingDB(db.DB, cfg.PingTimeout()); err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}

	repos := repository.NewRepositories(db)
	services := service.NewServices(repos)
	h := handler.NewHTTPHandler(services)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(cfg.RequestTimeout()))

	// Health
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	// Teams
	r.Post("/team/add", h.CreateTeam)
	r.Get("/team/get", h.GetTeam)
	// Bonus
	r.Post("/team/deactivateMembers", h.DeactivateMembers)

	// Users
	r.Post("/users/setIsActive", h.SetUserActive)
	r.Get("/users/getReview", h.GetUserReviews)

	// Pull Requests
	r.Post("/pullRequest/create", h.CreatePullRequest)
	r.Post("/pullRequest/merge", h.MergePullRequest)
	r.Post("/pullRequest/reassign", h.ReassignReviewer)
	// Bonus: stats
	r.Get("/stats/user", h.GetUserStats)
	r.Get("/stats/overview", h.GetOverviewStats)

	server := &http.Server{
		Addr:              fmt.Sprintf(":%d", cfg.Port),
		Handler:           r,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout(),
	}

	go func() {
		log.Printf("server listening on :%d", cfg.Port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
	_ = db.Close()
}

func pingDB(db *sql.DB, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return db.PingContext(ctx)
}


