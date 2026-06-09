package dto

import (
	"time"

	m "github.com/venwex/spotify/internal/models"
)

type UpdateUserRequest struct {
	Username string `json:"username"`
}

type UserResponse struct {
	ID               int64              `json:"id"`
	Email            string             `json:"email"`
	Username         string             `json:"username"`
	Role             m.Role             `json:"role"`
	SubscriptionType m.SubscriptionType `json:"subscription_type"`
	CreatedAt        time.Time          `json:"created_at"`
	UpdatedAt        time.Time          `json:"updated_at"`
}
