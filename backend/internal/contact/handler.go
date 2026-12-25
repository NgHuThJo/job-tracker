package contact

type ContactHandler struct {
	svc *ContactService
}

func NewContactHandler(svc *ContactService) *ContactHandler {
	return &ContactHandler{
		svc: svc,
	}
}
