package task

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Task]
}

func NewService() *Service {
	return &Service{s: store.New[Task]()}
}

func (svc *Service) List() []Task {
	return svc.s.List()
}

func (svc *Service) Create(m Task) Task {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// tidy up
// minor wording
