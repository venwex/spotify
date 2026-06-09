package dto

import "time"

type TracksResponse struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	ArtistID  int64     `json:"artist_id"`
	AlbumID   int64     `json:"album_id"`
	GenreID   int64     `json:"genre_id"`
	Duration  int       `json:"duration"`
	Source    string    `json:"source"`
	IsActive  bool      `json:"is_active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type TrackWithArtist struct {
	ID         int64     `db:"id" json:"id"`
	Title      string    `db:"title" json:"title"`
	ArtistID   int64     `db:"artist_id" json:"artist_id"`
	ArtistName string    `db:"artist_name" json:"artist_name"`
	AlbumID    int64     `db:"album_id" json:"album_id"`
	GenreID    int64     `db:"genre_id" json:"genre_id"`
	Duration   int       `db:"duration" json:"duration"`
	Source     string    `db:"source" json:"source"`
	IsActive   bool      `db:"is_active" json:"is_active"`
	IsDeleted  bool      `db:"is_deleted" json:"is_deleted"`
	CreatedAt  time.Time `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time `db:"updated_at" json:"updated_at"`
}

type TrackPlayResponse struct {
	ID     int64  `json:"id"`
	Title  string `json:"title"`
	Source string `json:"source"`
}
