package organization

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(Organization{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// TODO clean this
// left a note for myself
