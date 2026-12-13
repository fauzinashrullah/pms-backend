package middleware

import (
	"context"
	"net/http"
	"pms-be/auth/utils"
	"pms-be/shared/errors"
)

type Middleware struct{
	
}

func (m *Middleware) RequireAuth() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			cookie, error := r.Cookie("access_token")
			if error != nil {
				errors.WriteHTTP(w, errors.New(errors.CodeUnauthorized, "Missing access token"))
				return
			}

			userID, err := utils.ValidateAccessToken(cookie.Value)
			if err != nil {
				errors.WriteHTTP(w, err)
				return
			}

			// Store the user ID in the request context for later use
			ctx := context.WithValue(r.Context(), "userID", userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
