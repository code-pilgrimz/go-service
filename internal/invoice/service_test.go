package invoice

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Invoice{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// wip: memory-leak
