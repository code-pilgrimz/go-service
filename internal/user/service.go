package user

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[User]
}

func NewService() *Service {
	return &Service{s: store.New[User]()}
}

func (svc *Service) List() []User {
	return svc.s.List()
}

func (svc *Service) Get(id int) (User, bool) {
	return svc.s.Get(id)
}

func (svc *Service) Create(m User) User {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
// left a note for myself
// tidy up
// TODO clean this
// tidy up
// check perf here
