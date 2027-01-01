package main

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/auth"
	"jobtracker/internal/contact"
	"jobtracker/internal/interview"
	"jobtracker/internal/job"
	"jobtracker/internal/user"
	"jobtracker/sql"
	"log/slog"
	"net/http"
	"os"
	"time"

	pgxdecimal "github.com/jackc/pgx-shopspring-decimal"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultPort = "8080"

// TODO: remove it once you are done testing
const hardcodedJwtSecret = "some-secret-string"

func main() {
	logger, err := initializeLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	slog.SetDefault(logger)

	dbConnectionString, isSet := os.LookupEnv("DB_CONNECTIONSTRING")
	if !isSet {
		slog.Error("database connection string env var is not set")
		os.Exit(1)
	}

	port, isSet := os.LookupEnv("PORT")
	if !isSet {
		port = DefaultPort
		slog.Info("server port env var is not set, using default",
			slog.String("port", DefaultPort))
	}

	ctx := context.Background()

	dbPool, err := openDb(ctx, dbConnectionString)
	if err != nil {
		slog.Error("failed to create database pool",
			slog.Any("error", err))
		os.Exit(1)
	}
	defer dbPool.Close()

	// Run migrations after obtaining the db pool
	if err := sql.RunMigrations(dbPool); err != nil {
		slog.Error("failed to run migration", slog.Any("error", err))
	}

	mux := http.NewServeMux()
	handlers := initializeRootHandler(dbPool, logger)
	// TODO: Replace hardcoded secret with env var secret later
	securityHandlers := auth.NewSecurityHandler(hardcodedJwtSecret)

	ogenServer, err := api.NewServer(handlers, securityHandlers)
	if err != nil {
		slog.Error("failed to initialize ogen server",
			slog.Any("error", err))
		os.Exit(1)
	}

	mux.HandleFunc("/healthz", handlers.GetHealth)
	mux.Handle("/api/v1/", http.StripPrefix("/api/v1", ogenServer))

	server := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	slog.Info("starting server",
		slog.String("addr", server.Addr))

	slog.Info("some random string to confirm that everything works as intended...",
		slog.Time("time", time.Now()), slog.String("port", port))

	if err := server.ListenAndServe(); err != nil {
		slog.Error("failed to create http server",
			slog.Any("error", err))
	}
}

func initializeRootHandler(pool *pgxpool.Pool, logger *slog.Logger) *RootHandler {
	queries := db.New(pool)

	userSvc := user.NewUserService(pool, queries, logger)
	jobSvc := job.NewJobService(pool, queries, logger)
	interviewSvc := interview.NewInterviewService(pool, queries, logger)
	contactSvc := contact.NewContactService(pool, queries, logger)
	authSvc := auth.NewAuthService(pool, queries, logger)

	userHandler := user.NewUserHandler(userSvc)
	jobHandler := job.NewJobHandler(jobSvc)
	interviewHandler := interview.NewInterviewHandler(interviewSvc)
	contactHandler := contact.NewContactHandler(contactSvc)
	authHandler := auth.NewAuthHandler(authSvc)
	rootHandler := NewRootHandler(userHandler, jobHandler, interviewHandler, contactHandler, authHandler)

	return rootHandler
}

func SayHello() {
	fmt.Print("hello hello, world!\n")
}

func (s *RootHandler) GetHealth(w http.ResponseWriter, r *http.Request) {
	SayHello()

	w.WriteHeader(http.StatusOK)
	w.Write([]byte("service is healthy\n"))
}

func initializeLogger() (*slog.Logger, error) {
	stdErrHandler := slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	})

	return slog.New(stdErrHandler), nil
}

func openDb(ctx context.Context, dbConnectionString string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dbConnectionString)

	if err != nil {
		return nil, fmt.Errorf("parse db connection string config: %w", err)
	}

	config.MaxConns = 10
	config.MinConns = 1
	config.MaxConnIdleTime = 30 * time.Minute
	config.AfterConnect = func(ctx context.Context, conn *pgx.Conn) error {
		pgxdecimal.Register(conn.TypeMap())
		return nil
	}

	pool, err := pgxpool.NewWithConfig(ctx, config)

	if err != nil {
		return nil, fmt.Errorf("create pool with db connection string config: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping db pool: %w", err)
	}

	return pool, nil
}
