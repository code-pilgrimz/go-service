package api_key

type ApiKey struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Prefix string `json:"prefix"`
	Revoked bool `json:"revoked"`
}
// left a note for myself
