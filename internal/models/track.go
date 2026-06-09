package models

import "time"

type Track struct {
	ID        int64     `json:"id" db:"id"`
	Title     string    `json:"title" db:"title"`
	ArtistID  int64     `json:"artist_id" db:"artist_id"`
	AlbumID   int64     `json:"album_id" db:"album_id"`
	GenreID   int64     `json:"genre_id" db:"genre_id"`
	Duration  int       `json:"duration" db:"duration"`
	Source    string    `json:"source" db:"source"`
	IsActive  bool      `json:"is_active" db:"is_active"`
	IsDeleted bool      `json:"is_deleted" db:"is_deleted"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}
