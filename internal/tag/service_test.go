package tag

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Tag{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// check perf here
// left a note for myself
