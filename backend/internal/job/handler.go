package job

import (
	"context"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/errs"
	"jobtracker/internal/misc"
	"log/slog"
	"net/url"
	"time"
)

type JobHandler struct {
	svc *JobService
}

func NewJobHandler(svc *JobService) *JobHandler {
	return &JobHandler{
		svc: svc,
	}
}

func (h *JobHandler) GetJob(ctx context.Context, params api.GetJobParams) (api.GetJobRes, error) {
	jobId := int64(params.ID)

	row, err := h.svc.GetJob(ctx, jobId)

	if err != nil {
		return nil, err
	}

	var urlRes api.URI
	if row.Url != "" {
		parsedUrl, err := url.Parse(row.Url)
		if err != nil {
			h.svc.Logger.Warn(errs.GetJobOp+":could not convert to url", slog.Any("url", row.Url))
		} else {
			urlRes = api.URI(*parsedUrl)
		}
	}

	res := &api.GetJobOK{
		ID:          api.NumericId(row.ID),
		UserId:      api.NumericId(row.UserID),
		Company:     api.NonEmptyString(row.Company),
		Role:        api.NonEmptyString(row.Role),
		Status:      api.JobStatus(row.Status),
		DateApplied: api.Date(row.DateApplied),
		Deadline:    api.Date(*row.Deadline),
		Notes:       api.EmptyStringDefault(row.Notes),
		URL:         urlRes,
		SalaryMin:   string(misc.DecimalToMoney(row.SalaryMin)),
		SalaryMax:   string(misc.DecimalToMoney(row.SalaryMax)),
	}

	return res, nil
}

func (h *JobHandler) CreateJob(ctx context.Context, req api.CreateJobReq) (api.CreateJobRes, error) {
	deadlineReq := misc.OptToPtr(req.Deadline, func(d api.NullableDate) time.Time {
		return time.Time(d)
	})

	urlReq := misc.OptToValue(req.URL, "", func(u api.URI) string {
		parsed := url.URL(u)
		return parsed.String()
	})

	salaryMinReq, err := misc.OptMoneyToDecimal(req.SalaryMin)
	if err != nil {
		h.svc.Logger.Error(errs.CreateJobOp+":failed to parse salary_min", slog.Any("error", err),
			slog.String("value", string(req.SalaryMin.Value)))
		return nil, err
	}
	salaryMaxReq, err := misc.OptMoneyToDecimal(req.SalaryMax)
	if err != nil {
		h.svc.Logger.Error(errs.CreateJobOp+":failed to parse salary_max", slog.Any("error", err),
			slog.String("value", string(req.SalaryMax.Value)))
		return nil, err
	}

	params := db.CreateJobParams{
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

	row, err := h.svc.CreateJob(ctx, params)

	if err != nil {
		return nil, err
	}

	var deadlineRes api.NilNullableDate
	if row.Deadline != nil {
		deadlineRes = api.NewNilNullableDate(api.NullableDate(*row.Deadline))
	}

	var urlRes api.URI
	if row.Url != "" {
		parsedUrl, err := url.Parse(row.Url)
		if err != nil {
			h.svc.Logger.Warn(errs.CreateJobOp+":could not convert to url", slog.Any("url", row.Url))
		} else {
			urlRes = api.URI(*parsedUrl)
		}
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
		URL:         api.URI(urlRes),
		SalaryMin:   misc.DecimalToMoney(row.SalaryMin),
		SalaryMax:   misc.DecimalToMoney(row.SalaryMax),
	}

	return &responseData, nil
}

func (h *JobHandler) DeleteJob(ctx context.Context, params api.DeleteJobParams) (api.DeleteJobRes, error) {
	id := int64(params.ID)

	err := h.svc.DeleteJob(ctx, id)

	if err == nil {
		return nil, err
	}

	return &api.DeleteJobNoContent{}, nil
}
