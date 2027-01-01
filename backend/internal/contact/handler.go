package contact

import (
	"context"
	"fmt"
	"jobtracker/db"
	"jobtracker/internal/api"
	"jobtracker/internal/misc"
	"time"
)

type ContactHandler struct {
	svc *ContactService
}

func NewContactHandler(svc *ContactService) *ContactHandler {
	return &ContactHandler{
		svc: svc,
	}
}

func (h *ContactHandler) CreateContact(ctx context.Context, req *api.CreateContactReq) (*api.CreateContactCreatedHeaders, error) {
	params := db.CreateContactParams{
		JobID:          int64(req.JobId),
		Name:           string(req.Name.Value),
		OutreachMethod: string(req.OutreachMethod),
		Role:           string(req.Role.Value),
		FollowupDate: misc.OptToPtr(req.FollowupDate, func(f api.NullableDate) time.Time {
			return time.Time(f)
		}),
		ResponseStatus: string(req.ResponseStatus),
		Notes:          string(req.Notes.Value),
	}

	row, err := h.svc.q.CreateContact(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.CreateContactCreatedHeaders{
		Location: fmt.Sprintf("%s/contacts", misc.GetCurrentAPIVersion()),
		Response: api.CreateContactCreated{

			ID:             api.NumericId(row.ID),
			Name:           api.EmptyStringDefault(row.Name),
			Role:           api.EmptyStringDefault(row.Role),
			OutreachMethod: api.OutreachMethod(row.OutreachMethod),
			OutreachDate:   api.Date(row.OutreachDate),
			ResponseStatus: api.ResponseStatus(row.ResponseStatus),
			FollowupDate: misc.PtrToValue(row.FollowupDate, api.NilNullableDate{Null: true},
				func(f time.Time) api.NilNullableDate {
					return api.NewNilNullableDate(api.NullableDate(f))
				}),
			Notes: api.EmptyStringDefault(row.Notes),
		},
	}

	return &res, nil
}

func (h *ContactHandler) GetContact(ctx context.Context, req api.GetContactParams) (api.GetContactRes, error) {
	params := int64(req.ID)

	row, err := h.svc.q.GetContact(ctx, params)

	if err != nil {
		return nil, err
	}

	res := api.GetContactOK{
		ID:             api.NumericId(row.ID),
		JobId:          api.NumericId(row.JobID),
		Name:           api.EmptyStringDefault(row.Name),
		Role:           api.EmptyStringDefault(row.Role),
		OutreachMethod: api.OutreachMethod(row.OutreachMethod),
		OutreachDate:   api.Date(row.OutreachDate),
		ResponseStatus: api.ResponseStatus(row.ResponseStatus),
		FollowupDate: misc.PtrToValue(row.FollowupDate, api.NilNullableDate{},
			func(f time.Time) api.NilNullableDate {
				return api.NewNilNullableDate(api.NullableDate(f))
			}),
		Notes: api.EmptyStringDefault(row.Notes),
	}

	return &res, nil
}

func (h *ContactHandler) DeleteContact(ctx context.Context, req api.DeleteContactParams) (api.DeleteContactRes, error) {
	params := int64(req.ID)

	err := h.svc.DeleteContact(ctx, params)

	if err != nil {
		return nil, err
	}

	return &api.DeleteContactNoContent{}, nil
}
