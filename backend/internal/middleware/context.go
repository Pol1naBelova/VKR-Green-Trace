package middleware

import (
	"context"

	"green-trace/internal/models"
)

type contextKey string

const (
	userIDKey contextKey = "user_id"
	emailKey  contextKey = "email"
	roleKey   contextKey = "role"
)

func WithUser(
	ctx context.Context,
	userID uint64,
	email string,
	role models.UserRole,
) context.Context {
	ctx = context.WithValue(ctx, userIDKey, userID)
	ctx = context.WithValue(ctx, emailKey, email)
	ctx = context.WithValue(ctx, roleKey, role)

	return ctx
}

func GetUserID(ctx context.Context) (uint64, bool) {
	value, ok := ctx.Value(userIDKey).(uint64)
	return value, ok
}

func GetUserEmail(ctx context.Context) (string, bool) {
	value, ok := ctx.Value(emailKey).(string)
	return value, ok
}

func GetUserRole(ctx context.Context) (models.UserRole, bool) {
	value, ok := ctx.Value(roleKey).(models.UserRole)
	return value, ok
}
