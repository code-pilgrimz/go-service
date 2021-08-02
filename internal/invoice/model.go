package invoice

type Invoice struct {
	ID int `json:"id"`
	Number string `json:"number"`
	Amount float64 `json:"amount"`
	Currency string `json:"currency"`
	Paid bool `json:"paid"`
}
