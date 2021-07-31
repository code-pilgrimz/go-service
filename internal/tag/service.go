package tag

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Tag]
}

func NewService() *Service {
	return &Service{s: store.New[Tag]()}
}

func (svc *Service) List() []Tag {
	return svc.s.List()
}

func (svc *Service) Create(m Tag) Tag {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// TODO clean this
