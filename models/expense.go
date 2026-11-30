package models

type Expense struct {
	ID          int64   `json:"id"`
	Amount      float64 `json:"amount"`
	Description string  `json:"description"`
	UserID      int64   `json:"user_id"`
}