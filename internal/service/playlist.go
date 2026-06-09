package service

import (
	"context"
	"strings"

	"github.com/venwex/spotify/internal/config"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type PlaylistService interface {
	CreatePlaylist(ctx context.Context, req dto.CreatePlaylistRequest) (*m.Playlist, error)
	GetPlaylists(ctx context.Context, userID int64) ([]m.Playlist, error)
	GetPlaylistByID(ctx context.Context, userID, playlistID int64) (*m.Playlist, error)
	UpdatePlaylist(ctx context.Context, req dto.UpdatePlaylistRequest) (*m.Playlist, error)
	DeletePlaylist(ctx context.Context, userID, playlistID int64) error
	GetTracksFromPlaylist(ctx context.Context, userID, playlistID int64) ([]m.Track, error)
	AddTrackToPlaylist(ctx context.Context, userID, playlistID, trackID int64) error
	DeleteTrackFromPlaylist(ctx context.Context, userID, playlistID, trackID int64) error
}

type playlistService struct {
	playlist repository.PlaylistRepository
	cfg      *config.Config
}

func NewPlaylistService(playlist repository.PlaylistRepository, cfg *config.Config) PlaylistService {
	return &playlistService{
		playlist: playlist,
		cfg:      cfg,
	}
}

func (svc *playlistService) CreatePlaylist(ctx context.Context, req dto.CreatePlaylistRequest) (*m.Playlist, error) {
	if strings.TrimSpace(req.PlaylistName) == "" {
		return nil, m.ErrInvalidPlaylistName
	}

	if req.SubscriptionType == m.SubscriptionFree {
		count, err := svc.playlist.CountPlaylists(ctx, req.UserID)
		if err != nil {
			return nil, err
		}

		if count >= svc.cfg.Limit.FreePlaylistLimit {
			return nil, m.ErrPlaylistLimitExceeded
		}
	}

	return svc.playlist.CreatePlaylist(ctx, req)
}

func (svc *playlistService) GetPlaylists(ctx context.Context, userID int64) ([]m.Playlist, error) {
	return svc.playlist.GetPlaylists(ctx, userID)
}

func (svc *playlistService) GetPlaylistByID(ctx context.Context, userID, playlistID int64) (*m.Playlist, error) {
	return svc.playlist.GetPlaylistByID(ctx, userID, playlistID)
}

func (svc *playlistService) UpdatePlaylist(ctx context.Context, req dto.UpdatePlaylistRequest) (*m.Playlist, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, m.ErrInvalidPlaylistName
	}

	return svc.playlist.UpdatePlaylist(ctx, req)
}

func (svc *playlistService) DeletePlaylist(ctx context.Context, userID, playlistID int64) error {
	return svc.playlist.DeletePlaylist(ctx, userID, playlistID)
}

func (svc *playlistService) GetTracksFromPlaylist(ctx context.Context, userID, playlistID int64) ([]m.Track, error) {
	_, err := svc.playlist.GetPlaylistByID(ctx, userID, playlistID)
	if err != nil {
		return nil, err
	}

	return svc.playlist.GetTracksFromPlaylist(ctx, userID, playlistID)
}

func (svc *playlistService) AddTrackToPlaylist(ctx context.Context, userID, playlistID, trackID int64) error {
	_, err := svc.playlist.GetPlaylistByID(ctx, userID, playlistID)
	if err != nil {
		return err
	}

	_, err = svc.playlist.GetTrackByID(ctx, trackID)
	if err != nil {
		return err
	}

	return svc.playlist.AddTrackToPlaylist(ctx, playlistID, trackID)
}

func (svc *playlistService) DeleteTrackFromPlaylist(ctx context.Context, userID, playlistID, trackID int64) error {
	_, err := svc.playlist.GetPlaylistByID(ctx, userID, playlistID)
	if err != nil {
		return err
	}

	return svc.playlist.DeleteTrackFromPlaylist(ctx, playlistID, trackID)
}
