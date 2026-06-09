package models

import "errors"

var (
	ErrInvalidCredentials          = errors.New("invalid credentials")
	ErrInvalidPassword             = errors.New("invalid password")
	ErrNotFound                    = errors.New("not found")
	ErrUserAlreadyExists           = errors.New("user already exists")
	ErrInvalidToken                = errors.New("invalid token")
	ErrInvalidID                   = errors.New("invalid id")
	ErrInvalidQueryParams          = errors.New("invalid query params")
	ErrDailyListeningLimitExceeded = errors.New("daily listening limit exceeded")
	ErrTrackNotFound               = errors.New("track not found")
	ErrInvalidPlaylistName         = errors.New("invalid playlist name")
	ErrPlaylistNotFound            = errors.New("playlist not found")
	ErrPlaylistLimitExceeded       = errors.New("playlist limit exceeded")
	ErrInvalidTrackName            = errors.New("invalid track name")
	ErrInvalidTrackSource          = errors.New("invalid track source")
	ErrInvalidTrackDuration        = errors.New("invalid track duration")
	ErrArtistNotFound              = errors.New("artist not found")
	ErrAlbumNotFound               = errors.New("album not found")
	ErrGenreNotFound               = errors.New("genre not found")
	ErrInvalidSubscriptionType     = errors.New("invalid subscription type")
)
