package services

import (
	"net/http"
	"pms-be/expenses/dto"
	"pms-be/expenses/models"
	"pms-be/shared/errors"
	"time"
)

func (s *ExpenseService) GetSummary(r *http.Request) (*models.ExpenseSummary, *errors.AppError) {
	userID, err := getUserID(r)
	if err != nil {
		return nil, err
	}

	var filter dto.ExpenseFilter
	today := time.Now()
	filter.Today = &today
	filter.UserID = userID

	startOfMonth := time.Date(
		today.Year(),
		today.Month(),
		1,
		0, 0, 0, 0,
		today.Location(),
	)

	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	filter.StartOfMonth = &startOfMonth
	filter.EndOfMonth = &endOfMonth

	summary, err := s.Repository.GetSummary(filter)
	if err != nil {
		return nil, err
	}

	return summary, nil
}
