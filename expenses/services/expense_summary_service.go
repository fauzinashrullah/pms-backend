package services

import (
	"net/http"
	"pms-be/expenses/dto"
	"pms-be/expenses/models"
	"pms-be/shared/errors"
	"time"
)

func (s *ExpenseService) GetSummary(r *http.Request, date time.Time) (*models.ExpenseSummary, *errors.AppError) {
	userID, err := getUserID(r)
	if err != nil {
		return nil, err
	}

	var filter dto.ExpenseFilter
	filter.Date = &date
	filter.UserID = userID

	startOfMonth := time.Date(
		date.Year(),
		date.Month(),
		1,
		0, 0, 0, 0,
		date.Location(),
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
