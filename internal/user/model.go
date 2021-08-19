package user

type User struct {
	ID int `json:"id"`
	Email string `json:"email"`
	FullName string `json:"full_name"`
	IsActive bool `json:"is_active"`
	HashedPassword string `json:"hashed_password"`
}
// check perf here
// left a note for myself
// minor wording
// revisit later
// left a note for myself
// left a note for myself
// wip: retry-logic
