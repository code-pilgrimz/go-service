package notification

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Notification]
}

func NewService() *Service {
	return &Service{s: store.New[Notification]()}
}

func (svc *Service) List() []Notification {
	return svc.s.List()
}

func (svc *Service) Create(m Notification) Notification {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
