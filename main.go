package main

import (
	"log"
	"net/http"
	"pms-be/databse"
	"pms-be/handlers"
	"pms-be/repositories"
	"pms-be/routes"
	"pms-be/services"
)

func main() {
	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal(err)
	}

	// Repository
	userRepository := &repositories.UserRepository{DB: db}

	// Service
	userService := &services.UserService{Repository: userRepository}

	// Handler
	authHandler := &handlers.AuthHandler{Service: userService}

	//Router
	router := routes.SetupRoutes(authHandler)

	log.Println("Server is running on port 8080...")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}