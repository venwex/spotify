package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
)

type AdminRepository interface {
	AddTrack(ctx context.Context, req dto.AddTrackRequest) (*m.Track, error)
	UpdateTrack(ctx context.Context, req dto.UpdateTrackRequest) (*m.Track, error)
	DeleteTrack(ctx context.Context, trackID int64) error
	ChangeSubscriptionType(ctx context.Context, req dto.ChangeSubscriptionRequest) (*m.User, error)
	GetArtistByID(ctx context.Context, artistID int64) (int64, error)
	GetAlbumByID(ctx context.Context, albumID int64) (int64, error)
	GetGenreByID(ctx context.Context, genreID int64) (int64, error)
	GetTrackByID(ctx context.Context, trackID int64) (int64, error)
	GetUserByID(ctx context.Context, userID int64) (int64, error)
}

type adminRepository struct {
	db *sqlx.DB
}

func NewAdminRepository(db *sqlx.DB) AdminRepository {
	return &adminRepository{db: db}
}

func (repo *adminRepository) AddTrack(ctx context.Context, req dto.AddTrackRequest) (*m.Track, error) {
	query := `insert into tracks (title, artist_id, album_id, genre_id, duration, source)
              values ($1, $2, $3, $4, $5, $6)
              returning id, title, artist_id, album_id, genre_id, duration, source`

	var track m.Track
	if err := repo.db.GetContext(ctx, &track, query, req.Title, req.ArtistID, req.AlbumID, req.GenreID, req.Duration, req.Source); err != nil {
		return nil, err
	}

	return &track, nil
}

func (repo *adminRepository) UpdateTrack(ctx context.Context, req dto.UpdateTrackRequest) (*m.Track, error) {
	query := `update tracks set title = $2, artist_id = $3, album_id = $4, genre_id = $5, duration = $6, source = $7, updated_at = now() 
              where id = $1 and is_deleted = false
              returning id, title, artist_id, album_id, genre_id, duration, source`

	var track m.Track
	if err := repo.db.GetContext(ctx, &track, query, req.ID, req.Title, req.ArtistID, req.AlbumID, req.GenreID, req.Duration, req.Source); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrTrackNotFound
		}

		return nil, err
	}

	return &track, nil
}

func (repo *adminRepository) DeleteTrack(ctx context.Context, trackID int64) error {
	query := `update tracks set is_deleted = true, is_active = false, updated_at = now() 
              where id = $1 
                and is_deleted = false`

	result, err := repo.db.ExecContext(ctx, query, trackID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return m.ErrTrackNotFound
	}

	return nil
}

func (repo *adminRepository) ChangeSubscriptionType(ctx context.Context, req dto.ChangeSubscriptionRequest) (*m.User, error) {
	query := `update users set subscription_type = $1 where id = $2 
			  returning id, username, subscription_type`

	var user m.User
	if err := repo.db.GetContext(ctx, &user, query, req.SubscriptionType, req.UserID); err != nil {
		return nil, err
	}

	return &user, nil
}

func (repo *adminRepository) GetArtistByID(ctx context.Context, artistID int64) (int64, error) {
	query := `select id from artists where id = $1`

	if err := repo.db.GetContext(ctx, &artistID, query, artistID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrArtistNotFound
		}

		return 0, err
	}

	return artistID, nil
}

func (repo *adminRepository) GetAlbumByID(ctx context.Context, albumID int64) (int64, error) {
	query := `select id from albums where id = $1`

	if err := repo.db.GetContext(ctx, &albumID, query, albumID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrAlbumNotFound
		}

		return 0, err
	}

	return albumID, nil
}

func (repo *adminRepository) GetGenreByID(ctx context.Context, genreID int64) (int64, error) {
	query := `select id from genres where id = $1`

	if err := repo.db.GetContext(ctx, &genreID, query, genreID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrGenreNotFound
		}

		return 0, err
	}

	return genreID, nil
}

func (repo *adminRepository) GetTrackByID(ctx context.Context, trackID int64) (int64, error) {
	query := `select id from tracks 
          	  where id = $1 
          	    and is_deleted = false 
          	    and is_active = true`

	var id int64
	if err := repo.db.GetContext(ctx, &id, query, trackID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrTrackNotFound
		}

		return 0, err
	}

	return id, nil
}

func (r *adminRepository) GetUserByID(ctx context.Context, userID int64) (int64, error) {
	query := `select id from users where id = $1`

	var id int64
	if err := r.db.GetContext(ctx, &id, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, m.ErrNotFound
		}
		return 0, err
	}

	return id, nil
}
