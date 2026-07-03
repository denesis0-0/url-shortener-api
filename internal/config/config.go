package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	RedisAddr   string
	RedisPass   string
	RedisDB     int
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "8080"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://shortener:shortener@localhost:5433/shortener?sslmode=disable"),
		RedisAddr:   getEnv("REDIS_ADDR", "localhost:6380"),
		RedisPass:   getEnv("REDIS_PASS", ""),
		RedisDB:     0,
	}
}

func getEnv(key string, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	return value
}
