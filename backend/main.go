package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const DefaultPort = "8080"

func main() {
	logger, err := initializeLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to initialize logger: %v\n", err)
		os.Exit(1)
	}
	slog.SetDefault(logger)

	slog.Info("the app is working so far...", slog.String("somekey", "some message"), slog.Bool("boolkey", true))
	slog.Info("another comment for good measure", slog.String("somekey", "some message"), slog.Bool("boolkey", true))

	// dbConnectionString, isSet := os.LookupEnv("DB_CONNECTIONSTRING")
	// if !isSet {
	// 	slog.Error("database connection string env var is not set")
	// 	os.Exit(1)
	// }

	// port, isSet := os.LookupEnv("PORT")
	// if !isSet {
	// 	port = DefaultPort
	// 	slog.Info(fmt.Sprintf("server port env var is not set, default port %s used", DefaultPort))
	// }

	// ctx := context.Background()

	// dbPool, err := openDb(ctx, dbConnectionString)
	// if err != nil {
	// 	slog.Error("failed to create database pool",
	// 		slog.Any("error", err))
	// 	os.Exit(1)
	// }
	// defer dbPool.Close()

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
