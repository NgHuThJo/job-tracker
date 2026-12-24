package handler

import (
	"context"
	"errors"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/service"
	"log/slog"
	"net/url"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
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
	id := int64(params.ID)

	// Query from database
	row, err := h.svc.GetJob(ctx, id)

	if err, ok := handleDbError(h.svc.Logger, "GetJob", err); ok {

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
		DateApplied: api.Date(row.DateApplied),
		Deadline:    api.Date(*row.Deadline),
		Notes:       api.EmptyStringDefault(row.Notes),
		URL:         api.URI(parsedURI),
		SalaryMin:   string(toMoney(row.SalaryMin)),
		SalaryMax:   string(toMoney(row.SalaryMax)),
	}

	// Return response
	return res, nil
}

func (h *JobHandler) CreateJob(ctx context.Context, req api.CreateJobReq) (api.CreateJobRes, error) {
	var deadlineReq *time.Time
	if d, ok := req.Deadline.Get(); ok {

		parsed := time.Time(d)
		deadlineReq = &parsed
	}

	var urlReq string
	if u, ok := req.URL.Get(); ok {
		parsed := url.URL(u)
		urlReq = parsed.String()
	}

	salaryMinReq, err := toOptDecimal(req.SalaryMin)
	if err != nil {
		h.svc.Logger.Error("failed to parse salary_min", slog.Any("error", err),
			slog.String("value", string(req.SalaryMin.Value)))
		return nil, err
	}
	salaryMaxReq, err := toOptDecimal(req.SalaryMax)
	if err != nil {
		h.svc.Logger.Error("failed to parse salary_max", slog.Any("error", err),
			slog.String("value", string(req.SalaryMax.Value)))
		return nil, err
	}

	data := db.CreateJobParams{
		UserID:      int64(req.UserId),
		Company:     string(req.Company),
		Role:        string(req.Role),
		Status:      string(req.Status),
		DateApplied: time.Time(req.DateApplied),
		Deadline:    deadlineReq,
		Notes:       string(req.Notes.Or("")),
		Url:         urlReq,
		SalaryMin:   *salaryMinReq,
		SalaryMax:   *salaryMaxReq,
	}

	row, err := h.svc.CreateJob(ctx, data)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			h.svc.Logger.Error("failed to create job",
				slog.Any("error", err))

			return nil, err
		}

		if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
			h.svc.Logger.Error("postgres error",
				slog.String("code", pgErr.Code),
				slog.String("message", pgErr.Message),
				slog.String("detail", pgErr.Detail))
		} else {
			h.svc.Logger.Error("failed to create job", slog.Any("error", err))
		}

		return nil, err
	}

	var deadlineRes api.NilNullableDate
	if row.Deadline != nil {
		deadlineRes = api.NewNilNullableDate(api.NullableDate(*row.Deadline))
	}

	urlRes, err := url.Parse(row.Url)
	if err != nil {
		return nil, err
	}

	responseData := api.CreateJobCreated{
		ID:          api.NumericId(row.ID),
		UserId:      api.NumericId(row.UserID),
		Company:     api.NonEmptyString(row.Company),
		Role:        api.NonEmptyString(row.Role),
		Status:      api.JobStatus(row.Status),
		DateApplied: api.Date(row.DateApplied),
		Deadline:    deadlineRes,
		Notes:       api.EmptyStringDefault(row.Notes),
		URL:         api.URI(*urlRes),
		SalaryMin:   toMoney(row.SalaryMin),
		SalaryMax:   toMoney(row.SalaryMax),
	}

	return &responseData, nil
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
	id := int64(params.ID)

	err := h.svc.DeleteJob(ctx, id)

	if err == nil {
		return &api.DeleteJobNoContent{}, nil
	}

	if err, ok := handleDbError(h.svc.Logger, "DeleteJob", err); ok {
		return
	}

	if err != nil {
		return nil, err
	}

	return api.DeleteJobNoContent{}
}
