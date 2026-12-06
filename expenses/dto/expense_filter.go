package dto

import (
	"pms-be/expenses/models"
	"time"
)

type ExpenseFilter struct {
	UserID       int64
	StartDate    *time.Time
	EndDate      *time.Time
	Category     *models.ExpenseCategory
	Today        *time.Time
	StartOfMonth *time.Time
	EndOfMonth   *time.Time
}
