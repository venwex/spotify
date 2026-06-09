package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
)

type TrackRepository interface {
	GetTracks(ctx context.Context, page, limit int) ([]m.Track, error)
	GetTrack(ctx context.Context, id int64) (*m.Track, error)
	GetTrackByName(ctx context.Context, name string, offset, limit int) ([]dto.TrackWithArtist, error)
	GetUser(ctx context.Context, userID int64) (*m.User, error)
	AddListeningHistory(ctx context.Context, userID, trackID int64) error
	CountListeningHistory(ctx context.Context, userID int64) (int, error)
}

type trackRepository struct {
	db *sqlx.DB
}

func NewTrackRepo(db *sqlx.DB) TrackRepository {
	return &trackRepository{db: db}
}

func (repo *trackRepository) GetTracks(ctx context.Context, limit, offset int) ([]m.Track, error) {
	query := `select id, title, artist_id, album_id, genre_id, duration, source, is_active, created_at, updated_at
			  from tracks
			  where is_deleted = false and is_active = true
			  order by id desc    
			  limit $1
			  offset $2
           `

	var tracks []m.Track
	if err := repo.db.SelectContext(ctx, &tracks, query, limit, offset); err != nil {
		return nil, err
	}

	return tracks, nil
}

func (repo *trackRepository) GetTrack(ctx context.Context, id int64) (*m.Track, error) {
	if id < 1 {
		return nil, m.ErrInvalidID
	}

	query := `select id, title, artist_id, album_id, genre_id, duration, source, is_active, created_at, updated_at
			  from tracks
              where id = $1 
                and is_deleted = false 
                and is_active = true
			 `

	var track m.Track
	if err := repo.db.GetContext(ctx, &track, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrTrackNotFound
		}

		return nil, err
	}

	return &track, nil
}

func (repo *trackRepository) GetTrackByName(ctx context.Context, name string, offset, limit int) ([]dto.TrackWithArtist, error) {
	query := `select t.id, t.title, t.artist_id, t.album_id, t.genre_id, t.duration, t.source, t.is_active, t.created_at, t.updated_at, a.name
              from tracks t
              join artists a on a.id = t.artist_id
              where t.is_deleted = false 
                and t.is_active = true 
                and (t.title ilike '%' || $1 || '%' 
                    or a.name ilike '%' || $1 || '%')
              order by t.id desc      
              limit $2 offset $3
             `

	var tracks []dto.TrackWithArtist
	if err := repo.db.SelectContext(ctx, &tracks, query, name, limit, offset); err != nil {
		return nil, err
	}

	return tracks, nil
}

func (repo *trackRepository) GetUser(ctx context.Context, userID int64) (*m.User, error) {
	query := `select id, email, username, role, subscription_type, created_at, updated_at
              from users 
              where id = $1
			 `

	var user m.User
	if err := repo.db.GetContext(ctx, &user, query, userID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (repo *trackRepository) AddListeningHistory(ctx context.Context, userID, trackID int64) error {
	query := `insert into listening_history (user_id, track_id) values ($1, $2)`

	if _, err := repo.db.ExecContext(ctx, query, userID, trackID); err != nil {
		return err
	}

	return nil
}

func (repo *trackRepository) CountListeningHistory(ctx context.Context, userID int64) (int, error) {
	query := `select count(*) from listening_history where user_id = $1 and listened_at >= current_date`

	var count int
	if err := repo.db.GetContext(ctx, &count, query, userID); err != nil {
		return 0, err
	}

	return count, nil
}
