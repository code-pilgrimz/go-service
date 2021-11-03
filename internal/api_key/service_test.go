package api_key

import "testing"

func TestCreate(t *testing.T) {
	svc := NewService()
	v := svc.Create(ApiKey{})
	if v.ID == 0 {
		t.Fatal("expected id")
	}
}
