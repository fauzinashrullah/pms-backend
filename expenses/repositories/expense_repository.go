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
		"INSERT INTO expenses (title, quantity, amount, category, note, user_id, expense_date, created_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)",
		expense.Title,
		expense.Quantity,
		expense.Amount,
		expense.Category,
		expense.Description,
		expense.UserID,
		expenseDate,
		expense.CreatedAt)
	if err != nil {
		return &errors.AppError{
			Code:    errors.CodeDatabaseError,
			Message: "failed to create expense: " + err.Error(),
			Err:     err,
		}
	}
	return nil
}

func (r *ExpenseRepository) GetExpensesByUserID(filter dto.ExpenseFilter) ([]*dto.ExpenseResponse, *errors.AppError) {
	var note sql.NullString

	rows, err := r.DB.Query(
		`SELECT 
			id, 
			title, 
			quantity, 
			amount, 
			category, 
			expense_date,
			amount / NULLIF(quantity, 0) AS unit_price,
			note
		FROM expenses 
		WHERE user_id = $1
		AND expense_date >= $2
		AND expense_date <= $3
		AND ($4::text IS NULL OR category = $4)
		ORDER BY expense_date DESC, id DESC;`,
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
			&note); err != nil {
			return nil, errors.New(errors.CodeDatabaseError, err.Error())
		}
		response.Description = ""
		if note.Valid{
			response.Description = note.String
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
	row := r.DB.QueryRow("SELECT id, user_id, title, quantity, amount, category, note, expense_date FROM expenses WHERE id = $1", expenseID)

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
		"UPDATE expenses SET title = $1, quantity = $2, amount = $3, category = $4, note = $5, expense_date = $6 WHERE id = $7",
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
			), 0) AS daily
		FROM expenses
		WHERE user_id = $2
		`, filter.Date, filter.UserID)

	var summary models.ExpenseSummary
	err := row.Scan(
		&summary.Daily,
	)
	if err != nil {
		return nil, errors.New(errors.CodeInternalServerError, err.Error())
	}

	rows, err := r.DB.Query(
		`WITH months AS (
    SELECT generate_series(
        DATE_TRUNC('month', $2::date) - INTERVAL '3 months',
        DATE_TRUNC('month', $2::date),
        INTERVAL '1 month'
    )::date AS month
),
monthly_totals AS (
    SELECT
        DATE_TRUNC('month', expense_date)::date AS month,
    COUNT(*) AS transaction_count,
        SUM(amount) AS total
    FROM expenses
    WHERE user_id = $1
	AND expense_date >= DATE_TRUNC('month', $2::date) - INTERVAL '3 months'
      AND expense_date < DATE_TRUNC('month', $2::date) + INTERVAL '1 month'
    GROUP BY 1
)
SELECT
    TO_CHAR(m.month, 'YYYY-MM') AS month,
    COALESCE(mt.transaction_count, 0) AS transaction_count,
    COALESCE(mt.total, 0) AS total
FROM months m
LEFT JOIN monthly_totals mt ON mt.month = m.month
ORDER BY m.month DESC;
		`, filter.UserID, filter.Date)

	if err != nil {
		return nil, errors.New(errors.CodeInternalServerError, err.Error())
	}
	defer rows.Close()

	for rows.Next() {
		var monthlyHistory models.ExpenseHistory
		if err := rows.Scan(
			&monthlyHistory.Month,
			&monthlyHistory.TotalTransactions,
			&monthlyHistory.Total,
		); err != nil {
			return nil, errors.New(errors.CodeInternalServerError, err.Error())
		}
		summary.MonthlyHistory = append(summary.MonthlyHistory, monthlyHistory)
	}

	if err != rows.Err() {
		return nil, errors.New(errors.CodeInternalServerError, "Rows error")
	}

	rows, err = r.DB.Query(
		`SELECT
			SUM(amount) as total,
			category
		FROM expenses
		WHERE user_id = $1
		AND expense_date >= $2::date
		AND expense_date <= $3::date
		GROUP BY category
		ORDER BY category;
		`, filter.UserID, filter.StartOfMonth, filter.EndOfMonth)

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
