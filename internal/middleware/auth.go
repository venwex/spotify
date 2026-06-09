package middleware

import (
	"context"
	"log"
	"net/http"
	"strings"

	"github.com/venwex/spotify/internal/auth"
	u "github.com/venwex/spotify/internal/utils"
)

func AuthMiddleware(tm auth.TokenManager) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				u.WriteError(w, http.StatusUnauthorized, "Missing Authorization header")
				return
			}

			parts := strings.Fields(authHeader)
			if len(parts) != 2 || parts[0] != "Bearer" {
				u.WriteError(w, http.StatusUnauthorized, "Invalid Authorization header")
				return
			}

			claims, err := tm.ParseAccessToken(parts[1])
			if err != nil {
				log.Printf("error parsing access token: %v", err)
				u.WriteError(w, http.StatusUnauthorized, "Invalid access token")
				return
			}

			ctx := context.WithValue(r.Context(), u.UserIDKey, claims.ID)
			ctx = context.WithValue(ctx, u.UserRoleKey, claims.Role)
			ctx = context.WithValue(ctx, u.UserSubcriptionType, claims.SubscriptionType)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
