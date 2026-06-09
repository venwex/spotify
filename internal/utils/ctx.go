package utils

import (
	"context"

	m "github.com/venwex/spotify/internal/models"
)

type ContextKey string

var (
	UserIDKey           = ContextKey("UserID")
	UserRoleKey         = ContextKey("UserRole")
	UserSubcriptionType = ContextKey("UserSubcriptionType")
)

func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(UserIDKey).(int64)
	return userID, ok
}

func GetUserRole(ctx context.Context) (m.Role, bool) {
	userRole, ok := ctx.Value(UserRoleKey).(m.Role)
	return userRole, ok
}

func GetUserSubscriptionType(ctx context.Context) (m.SubscriptionType, bool) {
	userSubscriptionType, ok := ctx.Value(UserSubcriptionType).(m.SubscriptionType)
	return userSubscriptionType, ok
}
