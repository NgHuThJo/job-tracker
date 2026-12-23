package handler

import (
	"context"
	"errors"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/service"
	"log/slog"
	"net/http"
	"net/url"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

type JobHandler struct {
	svc *service.JobService
}

func NewJobHandler(svc *service.JobService) *JobHandler {
	return &JobHandler{
		svc: svc,
	}
}

func (h *JobHandler) GetJob(ctx context.Context, params api.GetJobParams) (api.GetJobRes, error) {
	// Create domain object
	pgID := int64(params.ID)

	// Query from database
	row, err := h.svc.GetJob(ctx, pgID)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return &api.NotFound{
				Code:    http.StatusNotFound,
				Message: "job not found",
			}, nil
		}

		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			h.svc.Logger.Error("postgres error",
				slog.String("code", pgErr.Code),
				slog.String("message", pgErr.Message),
				slog.String("detail", pgErr.Detail))
		} else {
			h.svc.Logger.Error("failed to get job", slog.Any("error", err))
		}

		return nil, err
	}

	var parsedURI api.URI
	if row.Url != "" {
		parsedUrl, err := url.Parse(row.Url)
		if err != nil {
			h.svc.Logger.Error("could not convert to url", slog.Any("error", err))
		} else {
			parsedURI = api.URI(*parsedUrl)
		}
	}

	// Convert to response DTO
	res := &api.GetJobOK{
		ID:          api.NumericId(row.ID),
		UserId:      api.NumericId(row.UserID),
		Company:     api.NonEmptyString(row.Company),
		Role:        api.NonEmptyString(row.Role),
		Status:      api.JobStatus(row.Status),
		DateApplied: api.Date(row.DateApplied.Time),
		Deadline:    api.Date(row.Deadline.Time),
		Notes:       api.EmptyStringDefault(row.Notes),
		URL:         api.URI(parsedURI),
		SalaryMin:   row.SalaryMin.Shift(2).IntPart(),
		SalaryMax:   row.SalaryMax.Shift(2).IntPart(),
	}

	// Return response
	return res, nil
}

func (h *JobHandler) CreateJob(ctx context.Context, req api.CreateJobReq) (api.CreateJobRes, error) {
	data := db.CreateJobParams{
		UserID:      int64(req.UserId),
		Company:     string(req.Company),
		Role:        string(req.Role),
		Status:      string(req.Status),
		DateApplied: Date(req.DateApplied),
		Deadline:    pgtype.Date{},
		Notes:       string(req.Notes.Or("")),
		Url:         string(req.URL.Or("")),
		SalaryMin:   toOptDecimal(req.SalaryMin),
		SalaryMax:   toOptDecimal(req.SalaryMax),
	}

	return api.CreateJobCreated{}
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
	h.svc.Logger.Info("in deletejob handler")
	return api.DeleteJobNoContent{}
}
