package project

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Project]
}

func NewService() *Service {
	return &Service{s: store.New[Project]()}
}

func (svc *Service) List() []Project {
	return svc.s.List()
}

func (svc *Service) Create(m Project) Project {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// TODO clean this
// tidy up
// TODO clean this
// left a note for myself
// tidy up
// TODO clean this
