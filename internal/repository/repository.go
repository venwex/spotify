package repository

import (
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	Auth     AuthRepository
	User     UserRepository
	Track    TrackRepository
	Fav      FavoriteRepository
	Playlist PlaylistRepository
	Admin    AdminRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Auth:     NewAuthRepo(db),
		User:     NewUserRepo(db),
		Track:    NewTrackRepo(db),
		Fav:      NewFavoriteRepository(db),
		Playlist: NewPlaylistRepository(db),
		Admin:    NewAdminRepository(db),
	}
}
