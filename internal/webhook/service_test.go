package webhook

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Webhook{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
