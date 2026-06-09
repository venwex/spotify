package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
	m "github.com/venwex/spotify/internal/models"
)

type Claims struct {
	ID               int64              `json:"id"`
	Role             m.Role             `json:"role"`
	SubscriptionType m.SubscriptionType `json:"subscription_type"`

	jwt.RegisteredClaims
}

type TokenManager interface {
	GenerateAccessToken(userID int64, role m.Role, subscriptionType m.SubscriptionType) (string, error)
	GenerateRefreshToken() (plainToken, tokenHash string, err error)
	HashRefreshToken(token string) string
	RefreshTokenExpiresAt() time.Time
	ParseAccessToken(tokenString string) (*Claims, error)
}

type tokenManager struct {
	secret          []byte
	accessTokenTTL  time.Duration
	refreshTokenTTL time.Duration
	issuer          string
}

func NewTokenManager(secret, issuer string, accessTokenTTL, refreshTokenTTL time.Duration) TokenManager {
	return &tokenManager{
		secret:          []byte(secret),
		accessTokenTTL:  accessTokenTTL,
		refreshTokenTTL: refreshTokenTTL,
		issuer:          issuer,
	}
}

func (tm *tokenManager) GenerateAccessToken(userID int64, role m.Role, subscriptionType m.SubscriptionType) (string, error) {
	now := time.Now()

	claims := &Claims{
		ID:               userID,
		Role:             role,
		SubscriptionType: subscriptionType,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   strconv.FormatInt(userID, 10),
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(tm.accessTokenTTL)),
			Issuer:    tm.issuer,
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	return token.SignedString(tm.secret)
}

func (tm *tokenManager) GenerateRefreshToken() (plainToken, tokenHash string, err error) {
	b := make([]byte, 32)

	if _, err = rand.Read(b); err != nil {
		return "", "", err
	}

	plainToken = base64.RawURLEncoding.EncodeToString(b)
	tokenHash = tm.HashRefreshToken(plainToken)

	return plainToken, tokenHash, nil
}

func (tm *tokenManager) HashRefreshToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (tm *tokenManager) RefreshTokenExpiresAt() time.Time {
	return time.Now().Add(tm.refreshTokenTTL)
}

func (tm *tokenManager) ParseAccessToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	token, err := jwt.ParseWithClaims(
		tokenString,
		claims,
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}

			return tm.secret, nil
		},
		jwt.WithIssuer(tm.issuer),
		jwt.WithExpirationRequired(),
	)

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, m.ErrInvalidToken
	}

	return claims, nil
}
