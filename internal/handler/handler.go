package handler

import "github.com/venwex/spotify/internal/service"

type Handler struct {
	Auth     *AuthHandler
	User     *UserHandler
	Track    *TrackHandler
	Fav      *FavHandler
	Playlist *PlaylistHandler
	Admin    *AdminHandler
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		Auth:     NewAuthHandler(svc.Auth),
		User:     NewUserHandler(svc.User),
		Track:    NewTrackHandler(svc.Track),
		Fav:      NewFavHandler(svc.Fav),
		Playlist: NewPlaylistHandler(svc.Playlist),
		Admin:    NewAdminHandler(svc.Admin),
	}
}
