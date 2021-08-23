package notification

type Notification struct {
	ID int `json:"id"`
	Kind string `json:"kind"`
	Message string `json:"message"`
	Read bool `json:"read"`
}
