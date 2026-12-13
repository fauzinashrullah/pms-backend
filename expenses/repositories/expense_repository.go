package repositories

import (
	"database/sql"
	"pms-be/expenses/dto"
	"pms-be/expenses/models"
	"pms-be/shared/errors"
	"time"
)

type ExpenseRepository struct {
	DB *sql.DB
}

func (r *ExpenseRepository) CreateExpense(expense *models.Expense) *errors.AppError {
	expenseDate, error := time.Parse("2006-01-02", expense.ExpenseDate)
	if error != nil {
		return errors.New(errors.CodeInvalidInput, error.Error())
	}

	_, err := r.DB.Exec(
		"INSERT INTO expenses (title, quantity, amount, category, description, user_id, expense_date) VALUES ($1, $2, $3, $4, $5, $6, $7)",
		expense.Title,
		expense.Quantity,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.UserID,
		expenseDate)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to create expense",
			Err:     err,
		}
	}
	return nil
}

func (r *ExpenseRepository) GetExpensesByUserID(filter dto.ExpenseFilter) ([]*dto.ExpenseResponse, *errors.AppError) {
	rows, err := r.DB.Query(
		`SELECT 
			id, 
			title, 
			quantity, 
			amount, 
			category, 
			expense_date,
			amount / NULLIF(quantity, 0) AS unit_price,
			description
		FROM expenses 
		WHERE user_id = $1
		AND expense_date >= $2
		AND expense_date <= $3
		AND ($4::text IS NULL OR category = $4)
		ORDER BY id DESC;`,
		filter.UserID, filter.StartOfMonth, filter.EndOfMonth, filter.Category,
	)
	if err != nil {
		return nil, errors.New(errors.CodeDatabaseError, err.Error())
	}
	defer rows.Close()

	var responses []*dto.ExpenseResponse
	for rows.Next() {
		var response dto.ExpenseResponse
		var expenseDate time.Time
		if err := rows.Scan(
			&response.ID,
			&response.Title,
			&response.Quantity,
			&response.Amount,
			&response.Category,
			&expenseDate,
			&response.UnitPrice,
			&response.Description); err != nil {
			return nil, errors.New(errors.CodeDatabaseError, err.Error())
		}
		response.ExpenseDate = expenseDate.Format("2006-01-02")
		responses = append(responses, &response)
	}

	if err := rows.Err(); err != nil {
		return nil, errors.New(errors.CodeDatabaseError, err.Error())
	}

	return responses, nil
}

func (r *ExpenseRepository) GetExpenseByID(expenseID int64) (*models.Expense, *errors.AppError) {
	row := r.DB.QueryRow("SELECT id, user_id, title, quantity, amount, category, description, expense_date FROM expenses WHERE id = $1", expenseID)

	var expense models.Expense
	err := row.Scan(&expense.ID, &expense.UserID, &expense.Title, &expense.Quantity, &expense.Amount, &expense.Category, &expense.Description, &expense.ExpenseDate)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New(errors.CodeInternalServerError, err.Error()) // No expense found
		}
		return nil, errors.New(errors.CodeInternalServerError, err.Error())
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

func (r *ExpenseRepository) GetSummary(filter dto.ExpenseFilter) (*models.ExpenseSummary, *errors.AppError) {
	row := r.DB.QueryRow(
		`SELECT
			COALESCE(SUM(amount)FILTER(
			WHERE expense_date = $1::date
			), 0) AS daily,
			COALESCE(SUM(amount)FILTER(
			WHERE expense_date >= $2::date
			AND expense_date <= $3::date
			), 0) AS monthly
		FROM expenses
		WHERE user_id = $4
		`, filter.Date, filter.StartOfMonth, filter.EndOfMonth, filter.UserID)

	var summary models.ExpenseSummary
	err := row.Scan(
		&summary.Daily,
		&summary.Monthly,
	)
	if err != nil {
		return nil, errors.New(errors.CodeInternalServerError, err.Error())
	}

	rows, err := r.DB.Query(
		`SELECT
			SUM(amount) as total,
			category
		FROM expenses
		WHERE user_id = $1
		GROUP BY category
		ORDER BY category;
		`, filter.UserID)

	if err != nil {
		return nil, errors.New(errors.CodeInternalServerError, err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var monthlyByCategory models.ExpenseCategoryMonth
		if err := rows.Scan(
			&monthlyByCategory.Total,
			&monthlyByCategory.Category,
		); err != nil {
			return nil, errors.New(errors.CodeInternalServerError, err.Error())
		}
		summary.MonthlyByCategory = append(summary.MonthlyByCategory, monthlyByCategory)
	}

	if err != rows.Err() {
		return nil, errors.New(errors.CodeInternalServerError, "Rows error")
	}

	return &summary, nil
}
