package api

import (
	"context"
	"net/http"
	"os"

	"github.com/rs/zerolog/log"
)

type contextKey string

const DeveloperIDKey contextKey = "developer_id"

// Simple header based developer API key middleware.
// Expects: X-API-Key: <api_key>
func APIKeyMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		apiKey := r.Header.Get("X-API-Key")
		if apiKey == "" {
			http.Error(w, "missing api key", http.StatusUnauthorized)
			return
		}
		// TODO: look up developer by apiKey in DB and set developer id in context.
		// For MVP: allow static API key match using env (for initial testing)
		if apiKey == os.Getenv("API_KEY_SECRET") {
			// developer id 1 for testing
			ctx := context.WithValue(r.Context(), DeveloperIDKey, int64(1))
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}
		log.Info().Msgf("invalid api key: %s", apiKey)
		http.Error(w, "invalid api key", http.StatusUnauthorized)
	})
}
