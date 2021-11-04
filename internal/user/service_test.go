package user

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(User{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
// TODO clean this
// off-by-one, fixed
// TODO clean this
// off-by-one, fixed
