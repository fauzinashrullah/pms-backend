package repositories

import (
	"database/sql"
	"pms-be/expenses/models"
	"pms-be/shared/errors"
)

type ExpenseRepository struct {
	DB *sql.DB
}

func (r *ExpenseRepository) CreateExpense(expense *models.Expense) *errors.AppError {
	_, err := r.DB.Exec(
		"INSERT INTO expenses (title, quantity, amount, category, description, user_id, expense_date) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		expense.Title,
		expense.Quantity,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.UserID,
		expense.ExpenseDate)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to create expense",
			Err:     err,
		}
	}
	return nil
}

func (r *ExpenseRepository) GetExpensesByUserID(userID int64) ([]*models.Expense, *errors.AppError) {
	rows, err := r.DB.Query(
		"SELECT id, user_id, title, quantity, amount, category, description, expense_date, created_at, updated_at FROM expenses WHERE user_id = $1",
		userID)
	if err != nil {
		return nil, &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to retrieve expenses",
			Err:     err,
		}
	}
	defer rows.Close()

	var expenses []*models.Expense
	for rows.Next() {
		var expense models.Expense
		if err := rows.Scan(&expense.ID, &expense.UserID, &expense.Title, &expense.Quantity, &expense.Amount, &expense.Category, &expense.Description, &expense.ExpenseDate, &expense.CreatedAt, &expense.UpdatedAt); err != nil {
			return nil, &errors.AppError{
				Code:    errors.CodeDatabaseError,
				Message: "failed to scan expense",
				Err:     err,
			}
		}
		expenses = append(expenses, &expense)
	}

	if err := rows.Err(); err != nil {
		return nil, &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to iterate over expenses",
			Err:     err,
		}
	}

	return expenses, nil
}

func (r *ExpenseRepository) GetExpenseByID(expenseID int64) (*models.Expense, *errors.AppError) {
	row := r.DB.QueryRow("SELECT id, user_id, title, quantity, amount, category, description, expense_date, created_at, updated_at FROM expenses WHERE id = $1", expenseID)

	var expense models.Expense
	err := row.Scan(&expense.ID, &expense.UserID, &expense.Title, &expense.Quantity, &expense.Amount, &expense.Category, &expense.Description, &expense.ExpenseDate, &expense.CreatedAt, &expense.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // No expense found
		}
		return nil, &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to scan expense",
			Err:     err,
		}
	}

	return &expense, nil
}

func (r *ExpenseRepository) DeleteExpense(expenseID int64) *errors.AppError {
	_, err := r.DB.Exec("DELETE FROM expenses WHERE id = $1", expenseID)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to delete expense",
			Err:     err,
		}
	}
	return nil
}

func (r *ExpenseRepository) UpdateExpense(expense *models.Expense) *errors.AppError {
	_, err := r.DB.Exec(
		"UPDATE expenses SET title = $1, quantity = $2, amount = $3, category = $4, description = $5, expense_date = $6 WHERE id = $7",
		expense.Title,
		expense.Quantity,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.ExpenseDate,
		expense.ID)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to update expense",
			Err:     err,
		}
	}
	return nil
}
