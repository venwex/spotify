package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	m "github.com/venwex/spotify/internal/models"
)

type UserRepository interface {
	GetUser(ctx context.Context, userID int64) (*m.User, error)
	UpdateUser(ctx context.Context, userID int64, username string) error
}

type userRepository struct {
	db *sqlx.DB
}

func NewUserRepo(db *sqlx.DB) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) GetUser(ctx context.Context, userID int64) (*m.User, error) {
	query := `select id, email, username, role, subscription_type, created_at, updated_at
              from users 
              where id = $1
			 `

	var user m.User
	if err := r.db.GetContext(ctx, &user, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, userID int64, username string) error {
	query := `update users set username = $1, updated_at = now() where id = $2`

	_, err := r.db.ExecContext(ctx, query, username, userID)
	return err
}
