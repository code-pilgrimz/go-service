package api_key

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[ApiKey]
}

func NewService() *Service {
	return &Service{s: store.New[ApiKey]()}
}

func (svc *Service) List() []ApiKey {
	return svc.s.List()
}

func (svc *Service) Create(m ApiKey) ApiKey {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
