package interview

type InterviewHandler struct {
	svc *InterviewService
}

func NewInterviewHandler(svc *InterviewService) *InterviewHandler {
	return &InterviewHandler{
		svc: svc,
	}
}
