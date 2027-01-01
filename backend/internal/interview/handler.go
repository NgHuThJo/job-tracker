package interview

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/misc"
	"time"
)

type InterviewHandler struct {
	svc *InterviewService
}

func NewInterviewHandler(svc *InterviewService) *InterviewHandler {
	return &InterviewHandler{
		svc: svc,
	}
}

func (h *InterviewHandler) CreateInterview(ctx context.Context, req *api.CreateInterviewReq) (api.CreateInterviewRes, error) {
	params := db.CreateInterviewParams{
		JobID: int64(req.JobId),
		Round: string(req.Round),
		ScheduledDate: misc.OptToPtr(req.ScheduledDate, func(s api.NullableDate) time.Time {
			return time.Time(s)
		}),
		Notes:   string(req.Notes.Or("")),
		Outcome: string(req.Outcome),
	}

	row, err := h.svc.CreateInterview(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.CreateInterviewCreatedHeaders{
		Location: fmt.Sprintf("%s/interviews", misc.GetCurrentAPIVersion()),
		Response: api.CreateInterviewCreated{
			ID:    api.NumericId(row.ID),
			JobId: api.NumericId(row.JobID),
			Round: api.Round(row.Round),
			ScheduledDate: misc.PtrToValue(row.ScheduledDate, api.NilNullableDate{Null: true}, func(s time.Time) api.NilNullableDate {
				return api.NewNilNullableDate(api.NullableDate(s))
			}),
			Notes:   api.EmptyStringDefault(row.Notes),
			Outcome: api.Outcome(row.Outcome),
		},
	}

	return &res, nil
}

func (h *InterviewHandler) GetInterview(ctx context.Context, req api.GetInterviewParams) (api.GetInterviewRes, error) {
	params := int64(req.ID)

	row, err := h.svc.GetInterview(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.GetInterviewOK{
		ID:    api.NumericId(row.ID),
		JobId: api.NumericId(row.JobID),
		Round: api.Round(row.Round),
		ScheduledDate: misc.PtrToValue(row.ScheduledDate, api.NilNullableDate{Null: true}, func(s time.Time) api.NilNullableDate {
			return api.NewNilNullableDate(api.NullableDate(s))
		}),
		Notes:   api.EmptyStringDefault(row.Notes),
		Outcome: api.Outcome(row.Outcome),
	}

	return &res, nil
}

func (h *InterviewHandler) DeleteInterview(ctx context.Context, req api.DeleteInterviewParams) (api.DeleteInterviewRes, error) {
	params := int64(req.ID)

	err := h.svc.DeleteInterview(ctx, params)

	if err != nil {
		return nil, err
	}

	return &api.DeleteInterviewNoContent{}, nil
}
