package handlers

import (
	"encoding/json"
	"net/http"
	"pms-be/auth/models"
	"pms-be/auth/services"
	"pms-be/auth/utils"
	"pms-be/shared/errors"
	"pms-be/shared/response"
	"time"
)

type AuthHandler struct {
	Service *services.AuthService
}

func (h *AuthHandler) SetupRoutes(mux *http.ServeMux) *http.ServeMux {
	// Register a new user
	mux.HandleFunc("POST /auth/users",
		func(w http.ResponseWriter, r *http.Request) {
			var user models.User
			if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
				errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid request payload"))
				return
			}

			if err := h.Service.RegisterUser(&user); err != nil {
				errors.WriteHTTP(w, err)
				return
			}

			response.JSON(w, http.StatusCreated, message("Register Success"))
		})
	// Login and authenticate user
	mux.HandleFunc("POST /auth/login",
		func(w http.ResponseWriter, r *http.Request) {
			var credentials struct {
				Email    string `json:"email"`
				Password string `json:"password"`
			}

			if err := json.NewDecoder(r.Body).Decode(&credentials); err != nil {
				errors.WriteHTTP(w, errors.New(errors.CodeInvalidInput, "Invalid request payload"))
				return
			}

			accessToken, refreshToken, err := h.Service.LoginUser(credentials.Email, credentials.Password)
			if err != nil {
				errors.WriteHTTP(w, err)
				return
			}

			utils.SetTokenCookie(
				w,
				"access_token",
				accessToken,
				utils.AccessTokenDuration,
				"/",
			)

			utils.SetTokenCookie(
				w,
				"refresh_token",
				refreshToken,
				utils.RefreshTokenDuration,
				"/auth",
			)

			response.JSON(w, http.StatusAccepted, message("Login Success"))
		})

	// Refresh access token using refresh token
	mux.HandleFunc("POST /auth/refresh",
		func(w http.ResponseWriter, r *http.Request) {
			cookie, error := r.Cookie("refresh_token")
			if error != nil {
				errors.WriteHTTP(w, errors.New(errors.CodeUnauthorized, "Refresh token not found"+error.Error()))
				return
			}

			newAccessToken, newRefreshToken, err := h.Service.RefreshAccessToken(cookie.Value)
			if err != nil {
				errors.WriteHTTP(w, err)
				return
			}

			utils.SetTokenCookie(
				w,
				"access_token",
				newAccessToken,
				utils.AccessTokenDuration,
				"/",
			)

			utils.SetTokenCookie(
				w,
				"refresh_token",
				newRefreshToken,
				utils.RefreshTokenDuration,
				"/auth",
			)

			response.JSON(w, http.StatusAccepted, message("Access token refreshed successfully"))
		})

	// logout user and revoke refresh token
	mux.HandleFunc("POST /auth/logout",
		func(w http.ResponseWriter, r *http.Request) {
			cookie, error := r.Cookie("refresh_token")
			if error != nil {
				errors.WriteHTTP(w, errors.New(errors.CodeUnauthorized, "Refresh token not found"))
				return
			}

			if err := h.Service.LogoutUser(cookie.Value); err != nil {
				errors.WriteHTTP(w, err)
				return
			}

			// Clear the cookies
			utils.SetTokenCookie(
				w,
				"access_token",
				"",
				-1*time.Hour,
				"/",
			)

			utils.SetTokenCookie(
				w,
				"refresh_token",
				"",
				-1*time.Hour,
				"/auth",
			)

			response.JSON(w, http.StatusAccepted, message("Logged out successfully"))
		})
	return mux
}

func message(msg string) map[string]string {
	return map[string]string{"message": msg}
}
