package models

import "time"

type Favorite struct {
	UserID    int64     `json:"user_id"`
	TrackID   int64     `json:"track_id"`
	CreatedAt time.Time `json:"created_at"`
}
