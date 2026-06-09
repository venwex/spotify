package config

import (
	"fmt"
)

type DBConfig struct {
	Host    string
	Port    string
	User    string
	Pass    string
	Name    string
	SSLMode string
}

func NewDBConfig() *DBConfig {
	return &DBConfig{
		Host:    getEnv("DB_HOST", "postgres"),
		Port:    getEnv("DB_PORT", "5432"),
		User:    getEnv("DB_USER", "postgres"),
		Pass:    getEnv("DB_PASSWORD", "password"),
		Name:    getEnv("DB_NAME", "postgres"),
		SSLMode: getEnv("DB_SSLMODE", "disable"),
	}
}

func (cfg *DBConfig) DSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		cfg.User, cfg.Pass, cfg.Host, cfg.Port, cfg.Name, cfg.SSLMode)
}
