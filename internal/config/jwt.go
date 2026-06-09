package config

import (
	"time"
)

type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Issuer          string
}

func NewJWTConfig() *JWTConfig {
	return &JWTConfig{
		Secret:          getEnv("JWT_SECRET", "secret"),
		AccessTokenTTL:  getDuration("JWT_ACCESS_TTL", 15*time.Minute),
		RefreshTokenTTL: getDuration("JWT_REFRESH_TTL", 30*24*time.Hour),
		Issuer:          getEnv("JWT_ISSUER", "default"),
	}
}
