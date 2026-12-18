package middleware

import (
	"net/http"
	"os"
	"strings"
)

type config struct {
	AllowedOrigins []string
}

func load() *config {
	origins := strings.Split(
		os.Getenv("ALLOWED_ORIGINS"),
		",",
	)

	for i := range origins {
		origins[i] = strings.TrimSpace(origins[i])
	}

	return &config{
		AllowedOrigins: origins,
	}
}

func (m *Middleware) CORS(next http.Handler) http.Handler {
	allowedOrigins := make(map[string]bool)
	config := load()

	for _, origin := range config.AllowedOrigins {
		allowedOrigins[origin] = true
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		if allowedOrigins[origin] {
			w.Header().Set("Access-Control-Allow-Origin", origin)
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.Header().Set("Access-Control-Allow-Credentials", "true")
			w.Header().Add("Vary", "Origin")
		}

		if r.Method == http.MethodOptions {
			if !allowedOrigins[origin] {
				http.Error(w, "Origin not allowed", http.StatusForbidden)
				return
			}

			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
