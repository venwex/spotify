package service

import (
	"context"

	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type FavoriteService interface {
	AddFavoriteTrack(ctx context.Context, userID, trackID int64) error
	GetFavoriteTracks(ctx context.Context, userID int64, page, limit int) ([]m.Track, error)
	DeleteFavoriteTrack(ctx context.Context, userID, trackID int64) error
}

type favoriteService struct {
	fav repository.FavoriteRepository
}

func NewFavoriteService(fav repository.FavoriteRepository) FavoriteService {
	return &favoriteService{fav: fav}
}

func (svc *favoriteService) AddFavoriteTrack(ctx context.Context, userID, trackID int64) error {
	_, err := svc.fav.GetTrackByID(ctx, trackID)
	if err != nil {
		return err
	}

	return svc.fav.AddFavoriteTrack(ctx, userID, trackID)
}

func (svc *favoriteService) GetFavoriteTracks(ctx context.Context, userID int64, page, limit int) ([]m.Track, error) {
	if limit > 100 {
		limit = 100
	}

	offset := (page - 1) * limit
	return svc.fav.GetFavoriteTracks(ctx, userID, limit, offset)
}

func (svc *favoriteService) DeleteFavoriteTrack(ctx context.Context, userID, trackID int64) error {
	return svc.fav.DeleteFavoriteTrack(ctx, userID, trackID)
}
