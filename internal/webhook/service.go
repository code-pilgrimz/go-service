package webhook

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Webhook]
}

func NewService() *Service {
	return &Service{s: store.New[Webhook]()}
}

func (svc *Service) List() []Webhook {
	return svc.s.List()
}

func (svc *Service) Create(m Webhook) Webhook {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// TODO clean this
// wip: audit-trail
