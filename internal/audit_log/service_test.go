package audit_log

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(AuditLog{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// TODO clean this
