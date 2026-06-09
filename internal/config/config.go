package config

import "github.com/joho/godotenv"

type Config struct {
	DB    *DBConfig
	JWT   *JWTConfig
	Limit *LimitConfig
	Redis *RedisConfig
}

func LoadConfig() (*Config, error) {
	_ = godotenv.Load()

	config := &Config{
		DB:    NewDBConfig(),
		JWT:   NewJWTConfig(),
		Limit: NewLimitConfig(),
		Redis: NewRedisConfig(),
	}

	return config, nil
}
