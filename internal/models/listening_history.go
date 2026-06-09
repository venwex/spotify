package models

import "time"

type ListeningHistory struct {
	ID         int64     `json:"id"`
	UserID     int64     `json:"user_id"`
	TrackID    int64     `json:"track_id"`
	ListenedAt time.Time `json:"listened_at"`
}
