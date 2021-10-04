package project

type Project struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Description string `json:"description"`
	Status string `json:"status"`
	Archived bool `json:"archived"`
}
// revisit later
// tidy up
// off-by-one, fixed
