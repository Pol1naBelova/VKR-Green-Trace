package middleware

import (
	"net/http"

	"green-trace/internal/models"
)

func RoleMiddleware(allowedRoles ...models.UserRole) func(http.Handler) http.Handler {
	allowed := make(map[models.UserRole]struct{}, len(allowedRoles))

	for _, role := range allowedRoles {
		allowed[role] = struct{}{}
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			role, ok := GetUserRole(r.Context())
			if !ok {
				writeMiddlewareError(w, http.StatusUnauthorized, "user role not found in context")
				return
			}

			if _, exists := allowed[role]; !exists {
				writeMiddlewareError(w, http.StatusForbidden, "access denied")
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}
