package audit_log

import "github.com/code-pilgrimz/go-service/internal/store"

type Service struct {
	s *store.Store[AuditLog]
}

func NewService() *Service {
	return &Service{s: store.New[AuditLog]()}
}

func (svc *Service) List() []AuditLog {
	return svc.s.List()
}

func (svc *Service) Create(m AuditLog) AuditLog {
	id, v := svc.s.Create(m)
	v.ID = id
	return v
}
