package handler

import "jobtracker/internal/service"

type InterviewHandler struct {
	svc *service.InterviewService
}

func NewInterviewHandler(svc *service.InterviewService) *InterviewHandler {
	return &InterviewHandler{
		svc: svc,
	}
}
