package project

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Project{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// off-by-one, fixed
// check perf here
