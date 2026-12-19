package services

import (
	"net/http"
	"pms-be/expenses/dto"
	"pms-be/expenses/models"
	"pms-be/expenses/repositories"
	"pms-be/shared/errors"
	"strconv"
	"time"
)

type ExpenseService struct {
	Repository *repositories.ExpenseRepository
}

func (s *ExpenseService) CreateExpense(expense *models.Expense, r *http.Request) *errors.AppError {
	if err := expense.Validate(); err != nil {
		return err
	}

	userID, err := getUserID(r)
	if err != nil {
		return err
	}

	createdAt := time.Now()
	expense.UserID = userID
	expense.CreatedAt = createdAt.Format("2006-01-02 15:04:05")

	return s.Repository.CreateExpense(expense)
}

func (s *ExpenseService) GetExpensesByUserID(filter dto.ExpenseFilter, r *http.Request) ([]*dto.ExpenseResponse, *errors.AppError) {
	userID, err := getUserID(r)
	if err != nil {
		return nil, err
	}

	if filter.Date == nil {
		date := time.Now()
		filter.Date = &date
	}

	startDate := time.Date(
		filter.Date.Year(),
		filter.Date.Month(),
		1,
		0, 0, 0, 0,
		filter.Date.Location(),
	)

	// Akhir bulan
	endDate := time.Date(
		filter.Date.Year(),
		filter.Date.Month()+1,
		0,
		0, 0, 0, 0,
		filter.Date.Location(),
	)

	if filter.Monthly {
		filter.StartOfMonth = &startDate
		filter.EndOfMonth = &endDate
	} else {
		filter.StartOfMonth = filter.Date
		filter.EndOfMonth = filter.Date
	}

	if filter.Category != nil {
		if err := filter.Category.IsValid(); err != nil {
			return nil, err
		}
	}

	filter.UserID = userID
	return s.Repository.GetExpensesByUserID(filter)
}

func (s *ExpenseService) GetExpenseByID(expenseID int64, r *http.Request) (*models.Expense, *errors.AppError) {
	userID, err := getUserID(r)
	if err != nil {
		return nil, err
	}

	expense, err := s.Repository.GetExpenseByID(expenseID)
	if err != nil {
		return nil, err
	}
	if expense == nil {
		return nil, errors.New(errors.CodeNotFound, err.Error())
	}
	if expense.UserID != userID {
		return nil, errors.New(errors.CodeForbidden, err.Error())
	}
	return expense, nil
}

func (s *ExpenseService) DeleteExpense(expenseID int64, r *http.Request) *errors.AppError {
	userID, err := getUserID(r)
	if err != nil {
		return err

	}
	expense, err := s.Repository.GetExpenseByID(expenseID)
	if err != nil {
		return err
	}
	if expense == nil {
		return errors.New(errors.CodeNotFound, "Expense not found")

	}
	if expense.UserID != userID {
		return errors.New(errors.CodeForbidden, "You are not authorized to delete this expense")
	}
	return s.Repository.DeleteExpense(expenseID)
}

func (s *ExpenseService) UpdateExpense(expenseID string, newExpense *models.Expense, r *http.Request) *errors.AppError {

	expenseIDInt, error := strconv.ParseInt(expenseID, 10, 64)
	if error != nil {
		return &errors.AppError{
			Code:    errors.CodeInvalidInput,
			Message: "invalid expense ID",
			Err:     error,
		}
	}
	userID, err := getUserID(r)
	if err != nil {
		return err
	}

	expense, err := s.Repository.GetExpenseByID(expenseIDInt)
	if err != nil {
		return err
	}
	if expense == nil {
		return &errors.AppError{
			Code:    errors.CodeNotFound,
			Message: "expense not found",
		}
	}
	if expense.UserID != userID {
		return &errors.AppError{
			Code:    errors.CodeUnauthorized,
			Message: "You are not authorized to update this expense",
		}
	}
	if err := newExpense.Validate(); err != nil {
		return err
	}

	expense.Title = newExpense.Title
	expense.Quantity = newExpense.Quantity
	expense.Amount = newExpense.Amount
	expense.Category = newExpense.Category
	expense.Description = newExpense.Description
	expense.ExpenseDate = newExpense.ExpenseDate
	expense.UserID = userID

	return s.Repository.UpdateExpense(expense)
}

func getUserID(r *http.Request) (int64, *errors.AppError) {
	userID, ok := r.Context().Value("userID").(int64)
	if !ok {
		return 0, &errors.AppError{
			Code:    errors.CodeUnauthorized,
			Message: "User not authenticated",
		}
	}
	return userID, nil
}
