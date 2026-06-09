package service

import (
	"context"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/venwex/spotify/internal/cache"
	"github.com/venwex/spotify/internal/config"
	"github.com/venwex/spotify/internal/dto"
	m "github.com/venwex/spotify/internal/models"
	"github.com/venwex/spotify/internal/repository"
)

type TrackService interface {
	GetTracks(ctx context.Context, page, limit int) ([]m.Track, error)
	GetTrack(ctx context.Context, id int64) (*m.Track, error)
	GetTrackByName(ctx context.Context, name string, page, limit int) ([]dto.TrackWithArtist, error)
	PlayTrack(ctx context.Context, userID, trackID int64, subscriptionType m.SubscriptionType) (*m.Track, error)
}

type trackService struct {
	track repository.TrackRepository
	redis *cache.RedisCache
	cfg   *config.Config
}

func NewTrackService(track repository.TrackRepository, redis *cache.RedisCache, cfg *config.Config) TrackService {
	return &trackService{
		track: track,
		redis: redis,
		cfg:   cfg,
	}
}

func (svc *trackService) GetTracks(ctx context.Context, page, limit int) ([]m.Track, error) {
	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	key := fmt.Sprintf("tracks:list:%d:%d", page, limit)

	var tracks []m.Track

	found, err := svc.redis.GetJSON(ctx, key, &tracks)
	if err != nil {
		log.Printf("failed to get tracks from Redis: %v", err)
	} else if found {
		return tracks, nil
	}

	offset := (page - 1) * limit

	tracks, err = svc.track.GetTracks(ctx, limit, offset)
	if err != nil {
		return nil, err
	}

	if err := svc.redis.SetJSON(ctx, key, tracks, 2*time.Minute); err != nil {
		log.Printf("failed to save tracks in Redis: %v", err)
	}

	return tracks, nil
}

func (svc *trackService) GetTrack(ctx context.Context, id int64) (*m.Track, error) {
	if id < 1 {
		return nil, m.ErrInvalidID
	}

	key := fmt.Sprintf("track:%d", id)

	var track m.Track

	found, err := svc.redis.GetJSON(ctx, key, &track)
	if err != nil {
		log.Printf("failed to get track from Redis: %v", err)
	} else if found {
		return &track, nil
	}

	trackFromDB, err := svc.track.GetTrack(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := svc.redis.SetJSON(ctx, key, trackFromDB, 10*time.Minute); err != nil {
		log.Printf("failed to store track in Redis: %v", err)
	}

	return trackFromDB, nil
}

func (svc *trackService) GetTrackByName(ctx context.Context, name string, page, limit int) ([]dto.TrackWithArtist, error) {
	if strings.TrimSpace(name) == "" {
		return nil, m.ErrInvalidQueryParams
	}

	if page <= 0 {
		page = 1
	}

	if limit <= 0 {
		limit = 10
	}

	if limit > 100 {
		limit = 100
	}

	key := fmt.Sprintf("tracks:search:%s:%d:%d", name, page, limit)

	var tracks []dto.TrackWithArtist

	found, err := svc.redis.GetJSON(ctx, key, &tracks)
	if err != nil {
		log.Printf("failed to get tracks search from Redis: %v", err)
	} else if found {
		return tracks, nil
	}

	offset := (page - 1) * limit

	tracks, err = svc.track.GetTrackByName(ctx, name, offset, limit)
	if err != nil {
		return nil, err
	}

	if err := svc.redis.SetJSON(ctx, key, tracks, 2*time.Minute); err != nil {
		log.Printf("failed to save tracks search in Redis: %v", err)
	}

	return tracks, nil
}

func (svc *trackService) PlayTrack(ctx context.Context, userID, trackID int64, subscriptionType m.SubscriptionType) (*m.Track, error) {
	if userID <= 0 || trackID <= 0 {
		return nil, m.ErrInvalidID
	}

	track, err := svc.track.GetTrack(ctx, trackID)
	if err != nil {
		return nil, err
	}

	if subscriptionType == m.SubscriptionFree {
		count, err := svc.track.CountListeningHistory(ctx, userID)
		if err != nil {
			return nil, err
		}

		if count >= svc.cfg.Limit.FreeDailyPlayLimit {
			return nil, m.ErrDailyListeningLimitExceeded
		}
	}

	if err := svc.track.AddListeningHistory(ctx, userID, trackID); err != nil {
		return nil, err
	}

	return track, nil
}

/*
func (svc *trackService) PlayTrack(ctx context.Context, userID, trackID int64, subscriptionType m.SubscriptionType) (*m.Track, error) {
	if userID <= 0 || trackID <= 0 {
		return nil, m.ErrInvalidID
	}

	track, err := svc.GetTrack(ctx, trackID)
	if err != nil {
		return nil, err
	}

	if subscriptionType == m.SubscriptionFree {
		now := time.Now()
		tomorrow := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location())
		ttl := time.Until(tomorrow)
		key := fmt.Sprintf("user:%d:daily_plays:%s", userID, now.Format("2006-01-02"))

		count, err := svc.redis.Increment(ctx, key, ttl)
		if err != nil {
			return nil, err
		}

		if count > int64(svc.cfg.Limit.FreeDailyPlayLimit) {
			return nil, m.ErrDailyListeningLimitExceeded
		}
	}

	if err := svc.track.AddListeningHistory(ctx, userID, trackID); err != nil {
		return nil, err
	}

	return track, nil
}
*/
