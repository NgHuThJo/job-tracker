package migrations

import (
	"embed"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

// Embedded files do not work with ../ for security reasons
//
//go:embed migrations/*.sql
var embedMigrations embed.FS

func RunMigrations(pool *pgxpool.Pool) error {
	db := stdlib.OpenDBFromPool(pool)
	defer db.Close()

	if err := db.Ping(); err != nil {
		return err
	}

	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("postgres"); err != nil {
		slog.Error("goose db dialect selection failed",
			slog.Any("error", err),
			slog.String("dialect", "postgres"))
		panic(err)
	}

	// Note: embedded filesystem preserves path prefixes, "migrations"
	// in this case
	if err := goose.Up(db, "migrations"); err != nil {
		slog.Error("migration failed",
			slog.Any("error", err))
		panic(err)
	}

	return nil
}
