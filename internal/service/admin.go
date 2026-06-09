package service

import (
	"context"
	"fmt"
	"log"
	"strings"

	"github.com/venwex/spotify/internal/cache"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type AdminService interface {
	AddTrack(ctx context.Context, req dto.AddTrackRequest) (*m.Track, error)
	UpdateTrack(ctx context.Context, req dto.UpdateTrackRequest) (*m.Track, error)
	DeleteTrack(ctx context.Context, trackID int64) error
	ChangeSubscription(ctx context.Context, req dto.ChangeSubscriptionRequest) error
}

type adminService struct {
	admin repository.AdminRepository
	redis *cache.RedisCache
}

func NewAdminService(admin repository.AdminRepository, redis *cache.RedisCache) AdminService {
	return &adminService{
		admin: admin,
		redis: redis,
	}
}

func (svc *adminService) AddTrack(ctx context.Context, req dto.AddTrackRequest) (*m.Track, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, m.ErrInvalidTrackName
	}

	if strings.TrimSpace(req.Source) == "" {
		return nil, m.ErrInvalidTrackSource
	}

	if req.Duration <= 0 {
		return nil, m.ErrInvalidTrackDuration
	}

	// get artist by id
	_, err := svc.admin.GetArtistByID(ctx, req.ArtistID)
	if err != nil {
		return nil, err
	}

	// get album by id
	_, err = svc.admin.GetAlbumByID(ctx, req.AlbumID)
	if err != nil {
		return nil, err
	}

	// get genre by id
	_, err = svc.admin.GetGenreByID(ctx, req.GenreID)
	if err != nil {
		return nil, err
	}

	track, err := svc.admin.AddTrack(ctx, req)
	if err != nil {
		return nil, err
	}

	return track, nil
}

func (svc *adminService) UpdateTrack(ctx context.Context, req dto.UpdateTrackRequest) (*m.Track, error) {
	if strings.TrimSpace(req.Title) == "" {
		return nil, m.ErrInvalidTrackName
	}

	if strings.TrimSpace(req.Source) == "" {
		return nil, m.ErrInvalidTrackSource
	}

	if req.Duration <= 0 {
		return nil, m.ErrInvalidTrackDuration
	}

	_, err := svc.admin.GetArtistByID(ctx, req.ArtistID)
	if err != nil {
		return nil, err
	}

	_, err = svc.admin.GetAlbumByID(ctx, req.AlbumID)
	if err != nil {
		return nil, err
	}

	_, err = svc.admin.GetGenreByID(ctx, req.GenreID)
	if err != nil {
		return nil, err
	}

	track, err := svc.admin.UpdateTrack(ctx, req)
	if err != nil {
		return nil, err
	}

	key := fmt.Sprintf("track:%d", track.ID)

	if err := svc.redis.DelJSON(ctx, key); err != nil {
		log.Printf("failed to delete track in Redis: %v", err)
	}

	return track, nil
}

func (svc *adminService) DeleteTrack(ctx context.Context, trackID int64) error {
	_, err := svc.admin.GetTrackByID(ctx, trackID)
	if err != nil {
		return err
	}

	if err := svc.admin.DeleteTrack(ctx, trackID); err != nil {
		return err
	}

	key := fmt.Sprintf("track:%d", trackID)
	if err := svc.redis.DelJSON(ctx, key); err != nil {
		log.Printf("failed to delete track in Redis: %v", err)
	}

	return nil
}

func (svc *adminService) ChangeSubscription(ctx context.Context, req dto.ChangeSubscriptionRequest) error {
	_, err := svc.admin.GetUserByID(ctx, req.UserID)
	if err != nil {
		return err
	}

	if req.SubscriptionType != m.SubscriptionFree && req.SubscriptionType != m.SubscriptionPremium {
		return m.ErrInvalidSubscriptionType
	}

	_, err = svc.admin.ChangeSubscriptionType(ctx, req)
	return err
}
