package models

import "pms-be/shared/errors"

type Expense struct {
	ID          int64           `json:"id"`
	Title       string          `json:"title"`
	Quantity    int64           `json:"quantity"`
	Amount      float64         `json:"amount"`
	Category    ExpenseCategory `json:"category"`
	ExpenseDate string          `json:"expense_date"`
	Description string          `json:"description"`
	UserID      int64           `json:"user_id"`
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

	if err := e.Category.IsValid(); err != nil {
		return err
	}

	if e.ExpenseDate == "" {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "expense date is required",
		}
	}

	return nil
}

func (c ExpenseCategory) IsValid() *errors.AppError {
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
		return nil
	default:
		return errors.New(errors.CodeInvalidInput, "invalid expense category")
	}
}

type ExpenseSummary struct {
	Daily             float64                `json:"daily"`
	MonthlyHistory    []ExpenseHistory         `json:"monthly"`
	MonthlyByCategory []ExpenseCategoryMonth `json:"monthlyByCategory"`
}

type ExpenseHistory struct {
	Month string  `json:"month"`
	TotalTransactions float64 `json:"transactions"`
	Total float64 `json:"total"`
}

type ExpenseCategoryMonth struct {
	Category ExpenseCategory `json:"category"`
	Total    float64         `json:"total"`
}

type ExpenseCategory string

const (
	CategoryKebutuhan   ExpenseCategory = "KEBUTUHAN"
	CategoryMakan       ExpenseCategory = "MAKAN"
	CategoryJajan       ExpenseCategory = "JAJAN"
	CategoryHighValue   ExpenseCategory = "HIGH_VALUE"
	CategoryWearable    ExpenseCategory = "WEARABLE"
	CategoryHousehold   ExpenseCategory = "HOUSEHOLD"
	CategoryOperasional ExpenseCategory = "OPERASIONAL"
	CategoryMaintenance ExpenseCategory = "MAINTENANCE"
	CategoryModifikasi  ExpenseCategory = "MODIFIKASI"
)
