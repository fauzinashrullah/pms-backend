package handlers

import (
	"encoding/json"
	"net/http"
	"pms-be/auth"
	"pms-be/models"
	"pms-be/services"
	"pms-be/utils"
)


type AuthHandler struct {
	Service *services.UserService
}

func (h *AuthHandler) GetAllUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.Service.GetAllUsers()
	if err != nil {
		http.Error(w, "Failed to fetch users", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func (h *AuthHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	if err := h.Service.CreateUser(&user); err != nil {
		http.Error(w, "Failed to create user", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) AuthenticateUser(w http.ResponseWriter, r *http.Request) {
	var credentials struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
		http.Error(w, "Invalid request payload", http.StatusBadRequest)
		return
	}

	accessToken, refreshToken := h.Service.AuthenticateUser(credentials.Email, credentials.Password)
	if accessToken == "" {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}


	utils.SetTokenCookie(
		w,
		"access_token",
		accessToken,
		auth.AccessTokenDuration,
		"/",
	)

	utils.SetTokenCookie(
		w,
		"refresh_token",
		refreshToken,
		auth.RefreshTokenDuration,
		"/auth",
	)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"message": "Authentication successful"})
}