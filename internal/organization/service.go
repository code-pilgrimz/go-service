package organization

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[Organization]
}

func NewService() *Service {
	return &Service{s: store.New[Organization]()}
}

func (svc *Service) List() []Organization {
	return svc.s.List()
}

func (svc *Service) Create(m Organization) Organization {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// tidy up
// revisit later
// TODO clean this
// TODO clean this
// minor wording
// TODO clean this
// revisit later
// minor wording
