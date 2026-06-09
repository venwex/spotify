package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/jmoiron/sqlx"
	m "github.com/venwex/spotify/internal/models"
)

type AuthRepository interface {
	CreateUser(ctx context.Context, user *m.User) (*m.User, error)
	GetUser(ctx context.Context, email, username string) (*m.User, error)
	UserExists(ctx context.Context, email, username string) (bool, error)
	UserExistsByLogin(ctx context.Context, login string) (bool, error)
	GetUserByLogin(ctx context.Context, login string) (*m.User, error)
	GetUserByID(ctx context.Context, id int64) (*m.User, error)
	SaveRefreshToken(ctx context.Context, userID int64, refreshHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, refreshToken string) (int64, error)
	RevokeRefreshToken(ctx context.Context, refreshToken string) error
}

type authRepository struct {
	db *sqlx.DB
}

func NewAuthRepo(db *sqlx.DB) *authRepository {
	return &authRepository{
		db: db,
	}
}

func (repo *authRepository) CreateUser(ctx context.Context, user *m.User) (*m.User, error) {
	query := `insert into users (email, username, password_hash)
	values ($1, $2, $3) 
	returning id, username, email
	`

	var createdUser m.User
	if err := repo.db.GetContext(ctx, &createdUser, query, user.Email, user.Username, user.Password); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}

		return nil, err
	}

	return &createdUser, nil
}

func (repo *authRepository) GetUser(ctx context.Context, email, username string) (*m.User, error) {
	query := `
		select id, email, username, password_hash, role, subscription_type, created_at, updated_at
		from users
		where email = $1 or username = $2
	`

	var user m.User
	if err := repo.db.GetContext(ctx, &user, query, email, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}

		return nil, err
	}

	return &user, nil
}

func (repo *authRepository) UserExists(ctx context.Context, email, username string) (bool, error) {
	query := `
		select exists (
			select 1 from users where email = $1 or username = $2
		)
	`

	var exists bool
	if err := repo.db.GetContext(ctx, &exists, query, email, username); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, m.ErrNotFound
		}

		return false, err
	}

	return exists, nil
}

func (repo *authRepository) UserExistsByLogin(ctx context.Context, login string) (bool, error) {
	query := `
		select exists (
			select 1 from users where email = $1 or username = $1
		)
	`

	var exists bool
	if err := repo.db.GetContext(ctx, &exists, query, login); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return false, m.ErrNotFound
		}

		return false, err
	}

	return exists, nil
}

func (repo *authRepository) GetUserByLogin(ctx context.Context, login string) (*m.User, error) {
	query := `select id, email, username, password_hash, role, subscription_type, created_at, updated_at from users where email = $1 or username = $1`

	var user m.User
	if err := repo.db.GetContext(ctx, &user, query, login); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}

		return nil, err
	}

	return &user, nil
}

func (repo *authRepository) GetUserByID(ctx context.Context, id int64) (*m.User, error) {
	query := `select id, email, username, password_hash, role, subscription_type, created_at, updated_at
			  from users
			  where id = $1
			  `

	var user m.User
	if err := repo.db.GetContext(ctx, &user, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}

		return nil, err
	}

	return &user, nil
}

func (repo *authRepository) SaveRefreshToken(ctx context.Context, userID int64, refreshHash string, expiresAt time.Time) error {
	query := `
		insert into refresh_token (user_id, token_hash, expires_at)
		values ($1, $2, $3)
	`

	_, err := repo.db.ExecContext(ctx, query, userID, refreshHash, expiresAt)
	return err
}

func (repo *authRepository) GetRefreshToken(ctx context.Context, refreshHash string) (int64, error) {
	query := `select user_id
			  from refresh_token 
			  where token_hash = $1 
			    and expires_at > now() 
			    and revoked_at is null
	`

	var userId int64
	if err := repo.db.GetContext(ctx, &userId, query, refreshHash); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrNotFound
		}

		return 0, err
	}

	return userId, nil
}

func (repo *authRepository) RevokeRefreshToken(ctx context.Context, refreshHash string) error {
	query := `
		update refresh_token
		set revoked_at = now()
		where token_hash = $1
		  and expires_at > now()
		  and revoked_at is null
	`

	result, err := repo.db.ExecContext(ctx, query, refreshHash)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return m.ErrNotFound
	}

	return nil
}
