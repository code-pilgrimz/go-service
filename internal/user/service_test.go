package user

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(User{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}

func TestGet(t *testing.T) {
	svc := NewService()
	created := svc.Create(User{})
	got, ok := svc.Get(created.ID)
	if !ok || got.ID != created.ID {
		t.Fatalf("expected to find user %d", created.ID)
	}
	if _, ok := svc.Get(99999); ok {
		t.Fatal("expected miss for unknown id")
	}
}
// TODO clean this
// off-by-one, fixed
// TODO clean this
// off-by-one, fixed
