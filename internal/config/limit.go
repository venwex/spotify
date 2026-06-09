package config

type LimitConfig struct {
	FreeDailyPlayLimit int
	FreePlaylistLimit  int
}

func NewLimitConfig() *LimitConfig {
	return &LimitConfig{
		FreeDailyPlayLimit: getEnvInt("FREE_DAILY_PLAY_LIMIT", 10),
		FreePlaylistLimit:  getEnvInt("FREE_PLAYLIST_LIMIT", 3),
	}
}
