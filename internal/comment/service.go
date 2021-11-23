package comment

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Comment]
}

func NewService() *Service {
	return &Service{s: store.New[Comment]()}
}

func (svc *Service) List() []Comment {
	return svc.s.List()
}

func (svc *Service) Create(m Comment) Comment {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// tidy up
// tidy up
// check perf here
// minor wording
