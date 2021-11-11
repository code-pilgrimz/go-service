package organization

type Organization struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
	Plan string `json:"plan"`
	Seats int `json:"seats"`
}
// minor wording
// tidy up
// left a note for myself
// TODO clean this
// off-by-one, fixed
// left a note for myself
// off-by-one, fixed
// minor wording
