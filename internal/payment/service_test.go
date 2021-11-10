package payment

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Payment{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// minor wording
