package service

import (
	"context"
	"strings"

	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type UserService interface {
	GetUser(ctx context.Context, userID int64) (*m.User, error)
	UpdateUser(ctx context.Context, userID int64, username string) error
}

type UserSvc struct {
	svc repository.UserRepository
}

func NewUserSvc(svc repository.UserRepository) *UserSvc {
	return &UserSvc{svc: svc}
}

func (s *UserSvc) GetUser(ctx context.Context, userID int64) (*m.User, error) {
	if userID < 0 {
		return nil, m.ErrInvalidID
	}

	user, err := s.svc.GetUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (s *UserSvc) UpdateUser(ctx context.Context, userID int64, username string) error {
	if userID < 0 {
		return m.ErrInvalidID
	}

	if strings.TrimSpace(username) == "" {
		return m.ErrInvalidCredentials
	}

	_, err := s.svc.GetUser(ctx, userID)
	if err != nil {
		return m.ErrNotFound
	}

	err = s.svc.UpdateUser(ctx, userID, username)
	return err
}
