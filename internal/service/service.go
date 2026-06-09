package service

import (
	"github.com/venwex/spotify/internal/auth"
	"github.com/venwex/spotify/internal/cache"
	"github.com/venwex/spotify/internal/config"
	"github.com/venwex/spotify/internal/repository"
)

type Service struct {
	Auth     AuthService
	User     UserService
	Track    TrackService
	Fav      FavoriteService
	Playlist PlaylistService
	Admin    AdminService

	tokenManager auth.TokenManager
}

func NewService(repos *repository.Repository, tokenManager auth.TokenManager, redis *cache.RedisCache, cfg *config.Config) *Service {
	return &Service{
		Auth:     NewAuthSvc(repos.Auth, tokenManager),
		User:     NewUserSvc(repos.User),
		Track:    NewTrackService(repos.Track, redis, cfg),
		Fav:      NewFavoriteService(repos.Fav),
		Playlist: NewPlaylistService(repos.Playlist, cfg),
		Admin:    NewAdminService(repos.Admin, redis),
	}
}
