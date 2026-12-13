package main

import (
	"log"
	"net/http"
	"pms-be/auth/database"
	authHandler "pms-be/auth/handlers"
	"pms-be/auth/middleware"
	authRepo "pms-be/auth/repositories"
	authService "pms-be/auth/services"
	expenseHandler "pms-be/expenses/handlers"
	expenseRepo "pms-be/expenses/repositories"
	expenseService "pms-be/expenses/services"
)

func main() {
	// Connect to the database
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	// Ensure the database connection is closed when the main function exits
	defer db.Close()

	// Ping the database to ensure the connection is valid
	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Middleware
	middleware := &middleware.Middleware{}

	// Repository
	authRepository := &authRepo.AuthRepository{DB: db}
	expenseRepository := &expenseRepo.ExpenseRepository{DB: db}

	// Service
	authService := &authService.AuthService{Repository: authRepository}
	expenseService := &expenseService.ExpenseService{Repository: expenseRepository}

	// Handler
	authHandler := &authHandler.AuthHandler{Service: authService}
	expenseHandler := &expenseHandler.ExpenseHandler{Service: expenseService}

	// Setup routes
	authHandler.SetupRoutes(mux)
	expenseHandler.SetupRoutes(mux, middleware.RequireAuth())


handler := middleware.CORS(mux)

	// Start the server
	log.Println("Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", handler); err != nil {
		log.Fatal(err)
	}
}
