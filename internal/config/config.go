package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	HTTPPort            string
	DatabaseURL         string
	RedisURL            string
	JWTSecret           string
	JWTAccessTTL        time.Duration
	JWTRefreshTTL       time.Duration
	TransferQueueKey    string
	MonitorDashboard    bool
}

func Load() Config {
	_ = godotenv.Load()

	accessMin, _ := strconv.Atoi(getenv("JWT_ACCESS_MINUTES", "15"))
	refreshH, _ := strconv.Atoi(getenv("JWT_REFRESH_HOURS", "168"))
	accessTTL := time.Duration(accessMin) * time.Minute
	refreshTTL := time.Duration(refreshH) * time.Hour
	if accessTTL <= 0 {
		accessTTL = 15 * time.Minute
	}
	if refreshTTL <= 0 {
		refreshTTL = 7 * 24 * time.Hour
	}
	return Config{
		HTTPPort:         getenv("HTTP_PORT", "8080"),
		DatabaseURL:      getenv("DATABASE_URL", "postgres://api:api@localhost:5432/wallet?sslmode=disable"),
		RedisURL:         getenv("REDIS_URL", "redis://localhost:6379/0"),
		JWTSecret:        getenv("JWT_SECRET", "dev-secret-change-me"),
		JWTAccessTTL:     accessTTL,
		JWTRefreshTTL:    refreshTTL,
		TransferQueueKey: getenv("TRANSFER_QUEUE_KEY", "transfer_jobs"),
		MonitorDashboard: getenv("MONITOR_DASHBOARD", "true") == "true",
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
