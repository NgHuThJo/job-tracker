package handler

import (
	"errors"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func handleDbError(logger *slog.Logger, op string, err error) (error, bool) {
	if errors.Is(err, pgx.ErrNoRows) {
		logger.Warn(op+": not found", slog.Any("error", err))
		return err, true
	}

	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		switch pgErr.Code {
		// Unique violation
		case "23505":
			logger.Warn(op+": unique constraint violation", slog.String("constraint", pgErr.ConstraintName), slog.String("detail", pgErr.Detail))
			return err, true
		// FK, not-null, check, invalid input
		case "23503", "23502", "23514", "22P02":
			logger.Warn(op+": invalid data constraint", slog.String("code", pgErr.Code), slog.String("constraint", pgErr.ConstraintName), slog.String("detail", pgErr.Detail))
			return err, true
		}

		// For unexpected errors (log full details, but hide from client)
		logger.Error(op+": unexpected postgresql error",
			slog.String("code", pgErr.Code),
			slog.String("message", pgErr.Message),
			slog.String("constraint", pgErr.ConstraintName),
			slog.String("detail", pgErr.Detail),
			slog.Any("err", err))
	}

	return err, false
}
