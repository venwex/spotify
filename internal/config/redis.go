package config

type RedisConfig struct {
	Host string
	Port string
}

func NewRedisConfig() *RedisConfig {
	return &RedisConfig{
		Host: getEnv("REDIS_HOST", "redis"),
		Port: getEnv("REDIS_PORT", "6379"),
	}
}
