package config

import "os"

type Config struct {
	Port        string
	DatabaseURL string
	StaticDir   string
	CORSOrigin  string
}

func Load() Config {
	return Config{
		Port:        getEnv("PORT", "7001"),
		DatabaseURL: getEnv("DATABASE_URL", "postgres://app:change_me_for_real_use@localhost:5432/health_monitor?sslmode=disable"),
		StaticDir:   getEnv("STATIC_DIR", "../frontend/dist"),
		CORSOrigin:  getEnv("CORS_ORIGIN", "http://localhost:7000"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
