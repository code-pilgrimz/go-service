package comment

type Comment struct {
	ID int `json:"id"`
	Body string `json:"body"`
	AuthorId int `json:"author_id"`
	Edited bool `json:"edited"`
}
// tidy up
// left a note for myself
// revisit later
// off-by-one, fixed
