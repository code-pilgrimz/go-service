package task

type Task struct {
	ID int `json:"id"`
	Title string `json:"title"`
	Priority int `json:"priority"`
	Done bool `json:"done"`
	DueDate string `json:"due_date"`
}
// minor wording
// left a note for myself
// TODO clean this
