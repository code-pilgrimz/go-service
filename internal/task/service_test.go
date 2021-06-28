package task

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Task{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
