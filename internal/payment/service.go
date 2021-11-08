package payment

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Payment]
}

func NewService() *Service {
	return &Service{s: store.New[Payment]()}
}

func (svc *Service) List() []Payment {
	return svc.s.List()
}

func (svc *Service) Create(m Payment) Payment {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// TODO clean this
// left a note for myself
