package utils

import (
	"net/http"
	"time"
)

func SetTokenCookie(
	w http.ResponseWriter, 
	name string,
	value string,
	maxAge time.Duration,
	path string,
) {
	http.SetCookie(w, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     path,
		HttpOnly: true,
		Secure:   true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(maxAge.Seconds()),
	})
	
} 