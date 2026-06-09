package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/jmoiron/sqlx"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
)

type PlaylistRepository interface {
	CreatePlaylist(ctx context.Context, req dto.CreatePlaylistRequest) (*m.Playlist, error)
	GetPlaylists(ctx context.Context, userID int64) ([]m.Playlist, error)
	GetPlaylistByID(ctx context.Context, userID, playlistID int64) (*m.Playlist, error)
	UpdatePlaylist(ctx context.Context, req dto.UpdatePlaylistRequest) (*m.Playlist, error)
	DeletePlaylist(ctx context.Context, userID, playlistID int64) error
	GetTrackByID(ctx context.Context, id int64) (*m.Track, error)
	GetTracksFromPlaylist(ctx context.Context, userID, playlistID int64) ([]m.Track, error)
	AddTrackToPlaylist(ctx context.Context, playlistID, trackID int64) error
	DeleteTrackFromPlaylist(ctx context.Context, playlistID, trackID int64) error
	CountPlaylists(ctx context.Context, userID int64) (int, error)
}

type playlistRepository struct {
	db *sqlx.DB
}

func NewPlaylistRepository(db *sqlx.DB) PlaylistRepository {
	return &playlistRepository{db: db}
}

func (repo *playlistRepository) CreatePlaylist(ctx context.Context, req dto.CreatePlaylistRequest) (*m.Playlist, error) {
	query := `insert into playlists (user_id, title, description) values ($1, $2, $3) returning id, title`

	var playlist m.Playlist
	if err := repo.db.GetContext(ctx, &playlist, query, req.UserID, req.PlaylistName, req.Description); err != nil {
		return nil, err
	}

	return &playlist, nil
}

func (repo *playlistRepository) GetPlaylists(ctx context.Context, userID int64) ([]m.Playlist, error) {
	query := `select id, user_id, title, description, is_deleted, created_at, updated_at
             from playlists
             where user_id = $1 and is_deleted is false
             order by id desc`

	var playlists []m.Playlist
	if err := repo.db.SelectContext(ctx, &playlists, query, userID); err != nil {
		return nil, err
	}

	return playlists, nil
}

func (repo *playlistRepository) GetPlaylistByID(ctx context.Context, userID, playlistID int64) (*m.Playlist, error) {
	query := `select id, user_id, title, description, is_deleted, created_at, updated_at
			  from playlists
			  where user_id = $1 and id = $2 and is_deleted is false`

	var playlist m.Playlist
	if err := repo.db.GetContext(ctx, &playlist, query, userID, playlistID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrPlaylistNotFound
		}

		return nil, err
	}

	return &playlist, nil
}

func (repo *playlistRepository) UpdatePlaylist(ctx context.Context, req dto.UpdatePlaylistRequest) (*m.Playlist, error) {
	query := `update playlists set title = $3, description = $4, updated_at = now() 
                 where user_id = $1 
                   and id = $2 
                   and is_deleted is false 
                 returning id, title, description`

	var playlist m.Playlist
	if err := repo.db.GetContext(ctx, &playlist, query, req.UserID, req.PlaylistID, req.Title, req.Description); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrPlaylistNotFound
		}

		return nil, err
	}

	return &playlist, nil
}

func (repo *playlistRepository) DeletePlaylist(ctx context.Context, userID, playlistID int64) error {
	query := `update playlists set is_deleted = true where id = $1 and user_id = $2 and is_deleted is false`

	result, err := repo.db.ExecContext(ctx, query, playlistID, userID)
	if err != nil {
		return err
	}

	affected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if affected == 0 {
		return m.ErrPlaylistNotFound
	}

	return nil
}

func (repo *playlistRepository) GetTracksFromPlaylist(ctx context.Context, userID, playlistID int64) ([]m.Track, error) {
	query := `select t.id, t.title, t.artist_id, t.album_id, t.genre_id,
		       t.duration, t.source, t.is_active, t.created_at, t.updated_at
		from playlist_tracks pt
		join playlists p on p.id = pt.playlist_id
		join tracks t on t.id = pt.track_id
		where pt.playlist_id = $1
		  and p.user_id = $2
		  and p.is_deleted = false
		  and t.is_deleted = false
		  and t.is_active = true
		order by pt.added_at desc`

	tracks := make([]m.Track, 0)
	if err := repo.db.SelectContext(ctx, &tracks, query, playlistID, userID); err != nil {
		return nil, err
	}

	return tracks, nil
}

func (repo *playlistRepository) AddTrackToPlaylist(ctx context.Context, playlistID, trackID int64) error {
	query := `insert into playlist_tracks (playlist_id, track_id) values ($1, $2) 
			  on conflict (playlist_id, track_id)
              do nothing`

	_, err := repo.db.ExecContext(ctx, query, playlistID, trackID)
	return err
}

func (repo *playlistRepository) DeleteTrackFromPlaylist(ctx context.Context, playlistID, trackID int64) error {
	query := `delete from playlist_tracks where playlist_id = $1 and track_id = $2`

	res, err := repo.db.ExecContext(ctx, query, playlistID, trackID)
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

func (repo *playlistRepository) GetTrackByID(ctx context.Context, id int64) (*m.Track, error) {
	query := `select id, title, artist_id, album_id, genre_id, duration, source, is_active, created_at, updated_at
			  from tracks
              where id = $1 
                and is_deleted = false 
                and is_active = true
			 `

	var track m.Track
	if err := repo.db.GetContext(ctx, &track, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, m.ErrNotFound
		}

		return nil, err
	}

	return &track, nil
}

func (repo *playlistRepository) CountPlaylists(ctx context.Context, userID int64) (int, error) {
	query := `select count(*) from playlists where user_id = $1 and is_deleted is false`

	var count int
	if err := repo.db.GetContext(ctx, &count, query, userID); err != nil {
		return 0, err
	}

	return count, nil
}
