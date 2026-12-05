package models

import "pms-be/shared/errors"

type Expense struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Quantity    int64           `json:"quantity"`
	Amount      float64         `json:"amount"`
	Category    ExpenseCategory `json:"category"`
	Description string          `json:"description"`
	UserID      int64           `json:"user_id"`
	ExpenseDate string          `json:"expense_date"`
	CreatedAt   string          `json:"created_at"`
	UpdatedAt   string          `json:"updated_at"`
}

func (e *Expense) Validate() *errors.AppError {
	if e.Title == "" {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "title is required",
		}
	}

	if e.Quantity <= 0 {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "quantity must be greater than zero",
		}
	}

	if e.Amount <= 0 {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "amount must be greater than zero",
		}
	}

	if !e.Category.isValid() {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "invalid expense category",
		}
	}

	if e.ExpenseDate == "" {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "expense date is required",
		}
	}

	return nil
}

func (c ExpenseCategory) isValid() bool {
	switch c {
	case CategoryKebutuhan,
		CategoryMakan,
		CategoryJajan,
		CategoryHighValue,
		CategoryWearable,
		CategoryHousehold,
		CategoryOperasional,
		CategoryMaintenance,
		CategoryModifikasi:
		return true
	default:
		return false
	}
}