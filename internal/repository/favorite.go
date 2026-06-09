package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	m "github.com/venwex/spotify/internal/models"
)

type FavoriteRepository interface {
	AddFavoriteTrack(ctx context.Context, userID, trackID int64) error
	GetTrackByID(ctx context.Context, trackID int64) (*m.Track, error)
	GetFavoriteTracks(ctx context.Context, userID int64, limit, offset int) ([]m.Track, error)
	DeleteFavoriteTrack(ctx context.Context, userID, trackID int64) error
}

type favoriteRepository struct {
	db *sqlx.DB
}

func NewFavoriteRepository(db *sqlx.DB) FavoriteRepository {
	return &favoriteRepository{db: db}
}

func (repo *favoriteRepository) AddFavoriteTrack(ctx context.Context, userID, trackID int64) error {
	query := `insert into favorites (user_id, track_id) 
			  values ($1, $2) 
			  on conflict (user_id, track_id) 
			  do update set is_deleted = false, created_at = now()
			 `

	_, err := repo.db.ExecContext(ctx, query, userID, trackID)
	return err
}

func (repo *favoriteRepository) GetFavoriteTracks(ctx context.Context, userID int64, limit, offset int) ([]m.Track, error) {
	query := `select t.id, t.title, t.artist_id, t.album_id, t.genre_id, t.duration,
			  t.source, t.is_active, t.is_deleted, t.created_at, t.updated_at
				from favorites f
				join tracks t on t.id = f.track_id
				where f.user_id = $1 and t.is_deleted is false and f.is_deleted is false and t.is_active is true
				order by f.track_id asc
				limit $2 offset $3
			  `

	var tracks []m.Track
	if err := repo.db.SelectContext(ctx, &tracks, query, userID, limit, offset); err != nil {
		return nil, err
	}

	return tracks, nil
}

func (repo *favoriteRepository) DeleteFavoriteTrack(ctx context.Context, userID, trackID int64) error {
	query := `update favorites set is_deleted = true where user_id = $1 and track_id = $2 and is_deleted = false`

	res, err := repo.db.ExecContext(ctx, query, userID, trackID)
	if err != nil {
		return err
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return m.ErrTrackNotFound
	}

	return nil
}

func (repo *favoriteRepository) GetTrackByID(ctx context.Context, trackID int64) (*m.Track, error) {
	query := `select id, title, artist_id, album_id, genre_id, duration, source, is_active, is_deleted, created_at, updated_at
              from tracks
              where id = $1 and is_deleted is false and is_active is true
              `

	var track m.Track
	if err := repo.db.GetContext(ctx, &track, query, trackID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrTrackNotFound
		}

		return nil, err
	}

	return &track, nil
}
