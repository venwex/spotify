package dto

import m "github.com/venwex/spotify/internal/models"

type AddTrackRequest struct {
	Title    string `json:"title"`
	ArtistID int64  `json:"artist_id"`
	AlbumID  int64  `json:"album_id"`
	GenreID  int64  `json:"genre_id"`
	Duration int    `json:"duration"`
	Source   string `json:"source"`
}

type AddTrackResponse struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	ArtistID int64  `json:"artist_id"`
	AlbumID  int64  `json:"album_id"`
	GenreID  int64  `json:"genre_id"`
	Duration int    `json:"duration"`
	Source   string `json:"source"`
}

type UpdateTrackRequest struct {
	ID       int64  `json:"-"`
	Title    string `json:"title"`
	ArtistID int64  `json:"artist_id"`
	AlbumID  int64  `json:"album_id"`
	GenreID  int64  `json:"genre_id"`
	Duration int    `json:"duration"`
	Source   string `json:"source"`
}

type UpdateTrackResponse struct {
	ID       int64  `json:"id"`
	Title    string `json:"title"`
	ArtistID int64  `json:"artist_id"`
	AlbumID  int64  `json:"album_id"`
	GenreID  int64  `json:"genre_id"`
	Duration int    `json:"duration"`
	Source   string `json:"source"`
}

type ChangeSubscriptionRequest struct {
	UserID           int64              `json:"-"`
	SubscriptionType m.SubscriptionType `json:"subscription_type"`
}
