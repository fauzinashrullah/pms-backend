package routes

import (
	"net/http"
	"pms-be/handlers"
)

func SetupRoutes(authHandler *handlers.AuthHandler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /users", authHandler.GetAllUsers)
	mux.HandleFunc("POST /users", authHandler.CreateUser)
	mux.HandleFunc("POST /auth", authHandler.AuthenticateUser)
	return mux
}