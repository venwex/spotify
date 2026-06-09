package service

import (
	"context"
	"errors"
	"strings"

	"github.com/venwex/spotify/internal/auth"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type AuthService interface {
	Register(ctx context.Context, r dto.RegisterRequest) (*m.User, error)
	Login(ctx context.Context, r dto.LoginRequest) (*m.AuthTokens, error)
	RefreshToken(ctx context.Context, refreshToken string) (*m.AuthTokens, error)
	LogOut(ctx context.Context, refreshToken string) error
}

type AuthSvc struct {
	auth         repository.AuthRepository
	tokenManager auth.TokenManager
}

func NewAuthSvc(auth repository.AuthRepository, tm auth.TokenManager) *AuthSvc {
	return &AuthSvc{
		auth:         auth,
		tokenManager: tm,
	}
}

func (svc *AuthSvc) Register(ctx context.Context, r dto.RegisterRequest) (*m.User, error) {
	if strings.TrimSpace(r.Email) == "" || strings.TrimSpace(r.Password) == "" {
		return nil, m.ErrInvalidCredentials
	}

	if len(r.Password) < 8 {
		return nil, m.ErrInvalidPassword
	}

	exists, err := svc.auth.UserExists(ctx, r.Email, r.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, m.ErrUserAlreadyExists
	}

	hash, err := auth.HashPassword(r.Password)
	if err != nil {
		return nil, err
	}

	user := &m.User{
		Email:    r.Email,
		Username: r.Username,
		Password: hash,
	}

	createdUser, err := svc.auth.CreateUser(ctx, user)
	if err != nil {
		return nil, err
	}

	return createdUser, nil
}

func (svc *AuthSvc) Login(ctx context.Context, r dto.LoginRequest) (*m.AuthTokens, error) {
	if strings.TrimSpace(r.Login) == "" {
		return nil, m.ErrInvalidCredentials
	}

	if len(r.Password) < 8 {
		return nil, m.ErrInvalidPassword
	}

	user, err := svc.auth.GetUserByLogin(ctx, r.Login)
	if errors.Is(err, m.ErrNotFound) {
		return nil, m.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if !auth.CompareHashAndPassword(user.Password, r.Password) {
		return nil, m.ErrInvalidCredentials
	}

	accessToken, err := svc.tokenManager.GenerateAccessToken(user.ID, user.Role, user.SubscriptionType)
	if err != nil {
		return nil, err
	}

	refreshToken, refreshHash, err := svc.tokenManager.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	expiresAt := svc.tokenManager.RefreshTokenExpiresAt()
	if err := svc.auth.SaveRefreshToken(ctx, user.ID, refreshHash, expiresAt); err != nil {
		return nil, err
	}

	return &m.AuthTokens{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (svc *AuthSvc) RefreshToken(ctx context.Context, refreshToken string) (*m.AuthTokens, error) {
	if strings.TrimSpace(refreshToken) == "" {
		return nil, m.ErrInvalidToken
	}

	refreshHash := svc.tokenManager.HashRefreshToken(refreshToken)

	userID, err := svc.auth.GetRefreshToken(ctx, refreshHash)
	if err != nil {
		return nil, err
	}

	user, err := svc.auth.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	newAccessToken, err := svc.tokenManager.GenerateAccessToken(user.ID, user.Role, user.SubscriptionType)
	if err != nil {
		return nil, err
	}

	newRefreshToken, newRefreshHash, err := svc.tokenManager.GenerateRefreshToken()
	if err != nil {
		return nil, err
	}

	if err := svc.auth.RevokeRefreshToken(ctx, refreshHash); err != nil {
		return nil, err
	}

	expiresAt := svc.tokenManager.RefreshTokenExpiresAt()
	if err := svc.auth.SaveRefreshToken(ctx, user.ID, newRefreshHash, expiresAt); err != nil {
		return nil, err
	}

	return &m.AuthTokens{
		AccessToken:  newAccessToken,
		RefreshToken: newRefreshToken,
	}, nil
}

func (svc *AuthSvc) LogOut(ctx context.Context, refreshToken string) error {
	if strings.TrimSpace(refreshToken) == "" {
		return m.ErrInvalidToken
	}

	refreshHash := svc.tokenManager.HashRefreshToken(refreshToken)

	if err := svc.auth.RevokeRefreshToken(ctx, refreshHash); err != nil {
		return err
	}

	return nil
}
