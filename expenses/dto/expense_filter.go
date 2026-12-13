package dto

import (
	"pms-be/expenses/models"
	"time"
)

type ExpenseFilter struct {
	UserID       int64
	Date         *time.Time
	Monthly      bool
	StartOfMonth *time.Time
	EndOfMonth   *time.Time
	Category     *models.ExpenseCategory
}
