package dto

import (
	m "github.com/venwex/spotify/internal/models"
)

type CreatePlaylistRequest struct {
	UserID           int64              `json:"-"`
	SubscriptionType m.SubscriptionType `json:"-"`
	PlaylistName     string             `json:"playlist_name"`
	Description      string             `json:"description"`
}

type CreatePlaylistResponse struct {
	ID    int64  `json:"playlist_id"`
	Title string `json:"title"`
}

type UpdatePlaylistRequest struct {
	UserID      int64  `json:"-"`
	PlaylistID  int64  `json:"-"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UpdatePlaylistResponse struct {
	ID          int64  `json:"playlist_id"`
	Title       string `json:"title"`
	Description string `json:"description"`
}
