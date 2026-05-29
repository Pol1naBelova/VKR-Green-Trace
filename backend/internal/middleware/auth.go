package middleware

import (
	"encoding/json"
	"net/http"
	"strings"

	"green-trace/internal/auth"
)

type ErrorResponse struct {
	Error string `json:"error"`
}

func AuthMiddleware(secret string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			header := r.Header.Get("Authorization")

			if header == "" {
				writeMiddlewareError(w, http.StatusUnauthorized, "authorization header is required")
				return
			}

			parts := strings.SplitN(header, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				writeMiddlewareError(w, http.StatusUnauthorized, "authorization header must be Bearer token")
				return
			}

			claims, err := auth.ParseToken(parts[1], secret)
			if err != nil {
				writeMiddlewareError(w, http.StatusUnauthorized, "invalid or expired token")
				return
			}

			ctx := WithUser(r.Context(), claims.UserID, claims.Email, claims.Role)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeMiddlewareError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(ErrorResponse{
		Error: message,
	})
}
