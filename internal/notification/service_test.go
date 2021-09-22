package notification

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Notification{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
