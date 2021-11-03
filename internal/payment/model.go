package payment

type Payment struct {
	ID int `json:"id"`
	Amount float64 `json:"amount"`
	Provider string `json:"provider"`
	Status string `json:"status"`
	Reference string `json:"reference"`
}
// tidy up
// revisit later
