package invoice

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Invoice]
}

func NewService() *Service {
	return &Service{s: store.New[Invoice]()}
}

func (svc *Service) List() []Invoice {
	return svc.s.List()
}

func (svc *Service) Create(m Invoice) Invoice {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// minor wording
