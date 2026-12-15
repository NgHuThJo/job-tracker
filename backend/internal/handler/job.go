package handler

import (
	"context"
	"jobtracker/internal/api"
)

type JobService interface {
	Get(ctx context.Context, id int64) (api.GetJobRes, error)
	Delete(ctx context.Context, id int64) (api, error)
}
