package comment

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Comment{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// check perf here
// wip: error-message
