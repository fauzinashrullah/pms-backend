package handlers

import (
	"encoding/json"
	"net/http"
	"pms-be/expenses/dto"
	"pms-be/expenses/models"
	"pms-be/expenses/services"
	"pms-be/shared/errors"
	"pms-be/shared/response"
	"strconv"
	"time"
)

type ExpenseHandler struct {
	Service *services.ExpenseService
}

func (h *ExpenseHandler) SetupRoutes(
	mux *http.ServeMux,
	auth func(http.Handler) http.Handler) *http.ServeMux {

	// Create a new expense
	mux.Handle("POST /expenses",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				var expense models.Expense
				if err := json.NewDecoder(r.Body).Decode(&expense); err != nil {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid request payload"))
					return
				}

				if err := h.Service.CreateExpense(&expense, r); err != nil {
					errors.WriteHTTP(w, err)
					return
				}

				response.JSON(w, http.StatusOK, message("Create expense success"))
			})))

	// Get expenses by user ID
	mux.Handle("GET /expenses",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				var date *time.Time
				var monthly bool

				if value := query.Get("date"); value != "" {
					parsed, error := time.Parse("2006-01-02", value)
					if error != nil {
						errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, error.Error()))
						return
					}
					date = &parsed
				}

				if value := query.Get("monthly"); value != "" {
					parsed, error := strconv.ParseBool(value)
					if error != nil {
						errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, error.Error()))
						return
					}
					monthly = parsed
				}else{
					monthly = false
				}

				var category *models.ExpenseCategory

				if value := query.Get("category"); value != "" {
					parsed := models.ExpenseCategory(value)
					category = &parsed
				}

				filter := &dto.ExpenseFilter{
					Date:     date,
					Monthly:  monthly,
					Category: category,
				}

				expenses, err := h.Service.GetExpensesByUserID(*filter, r)
				if err != nil {
					errors.WriteHTTP(w, err)
					return
				}

				response.JSON(w, http.StatusOK, expenses)
			})))

	// Get expense by ID
	mux.Handle("GET /expenses/{id}",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				expenseID := r.PathValue("id")
				if expenseID == "" {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Missing id parameter"))
					return
				}
				expenseIDInt, error := strconv.ParseInt(expenseID, 10, 64)
				if error != nil {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid id parameter"))
					return
				}

				expense, err := h.Service.GetExpenseByID(expenseIDInt, r)
				if err != nil {
					errors.WriteHTTP(w, err)
					return
				}
				if expense == nil {
					errors.WriteHTTP(w, errors.New(errors.CodeNotFound, "Expense not found"))
					return
				}

				response.JSON(w, http.StatusOK, expense)
			})))

	// Update an expense
	mux.Handle("PUT /expenses/{id}",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				expenseID := r.PathValue("id")
				if expenseID == "" {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Missing expense_id parameter"))
					return
				}

				var expense models.Expense
				if err := json.NewDecoder(r.Body).Decode(&expense); err != nil {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid request payload"))
					return
				}

				if err := h.Service.UpdateExpense(expenseID, &expense, r); err != nil {
					errors.WriteHTTP(w, err)
					return
				}

				response.JSON(w, http.StatusOK, message("Updated expense successfully"))
			})))

	// Delete an expense
	mux.Handle("DELETE /expenses/{id}",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				expenseID := r.PathValue("id")
				if expenseID == "" {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Missing expense_id parameter"))
					return
				}
				expenseIDInt, err := strconv.ParseInt(expenseID, 10, 64)
				if err != nil {
					errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid expense_id parameter"))
					return
				}

				if err := h.Service.DeleteExpense(expenseIDInt, r); err != nil {
					errors.WriteHTTP(w, err)
					return
				}

				response.JSON(w, http.StatusOK, message("Delete expense successfully"))
			})))

	// Summary
	mux.Handle("GET /expenses/summary",
		auth(http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {
				query := r.URL.Query()
				var date time.Time

				if value := query.Get("date"); value != "" {
					parsed, error := time.Parse("2006-01-02", value)
					if error != nil {
						errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, error.Error()))
						return
					}
					date = parsed
				}
				summaryOverview, err := h.Service.GetSummary(r,date)
				if err != nil {
					errors.WriteHTTP(w, err)
					return
				}
				response.JSON(w, http.StatusOK, summaryOverview)
			})))

	return mux
}

func message(msg string) map[string]string {
	return map[string]string{"message": msg}
}