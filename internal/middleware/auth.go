package middleware

import (
	"encoding/json"
	"log"
	"net/http"
)

// APIKeyMiddleware validates API key from X-API-Key header
func APIKeyMiddleware(validAPIKey string) func(http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			apiKey := r.Header.Get("X-API-Key")

			if apiKey == "" {
				log.Printf("❌ Missing API key from %s", r.RemoteAddr)
				http.Error(w, "Missing API key. Please provide X-API-Key header.", http.StatusUnauthorized)
				return
			}

			if apiKey != validAPIKey {
				log.Printf("❌ Invalid API key from %s", r.RemoteAddr)
				http.Error(w, "Invalid API key", http.StatusUnauthorized)
				return
			}

			// API key is valid, proceed to handler
			next(w, r)
		}
	}
}

// HealthCheckHandler returns server health status
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "healthy",
		"service": "receipt-generator",
		"version": "1.0.0",
	})
}
