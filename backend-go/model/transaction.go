package model

type TransactionResponse struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	Category string `json:"category"`
	Amount   int    `json:"amount"`
	Memo     string `json:"memo"`
}
