package dto

import (
	"pms-be/expenses/models"
)

type ExpenseResponse struct {
	ID          int64
	Title       string
	Quantity    int64
	Amount      float64
	Category    models.ExpenseCategory
	ExpenseDate string
	UnitPrice   float64
	Description string
}
