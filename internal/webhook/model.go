package webhook

type Webhook struct {
	ID int `json:"id"`
	Url string `json:"url"`
	Event string `json:"event"`
	Active bool `json:"active"`
	Secret string `json:"secret"`
}
// left a note for myself
