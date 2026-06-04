package config

import (
	"os"
	"strconv"
	"strings"
)

type Config struct {
	DBDriver    string
	DBDSN       string
	JWTSecret   string
	JWTTTLHours int
	HTTPAddr    string
	CORSOrigins []string
}

func Load() Config {
	return Config{
		DBDriver:    getenv("DB_DRIVER", "postgres"),
		DBDSN:       getenv("DB_DSN", ""),
		JWTSecret:   getenv("JWT_SECRET", "dev-secret"),
		JWTTTLHours: getenvInt("JWT_TTL_HOURS", 12),
		HTTPAddr:    getenv("HTTP_ADDR", ":8080"),
		CORSOrigins: strings.Split(getenv("CORS_ORIGINS", "http://localhost:5173"), ","),
	}
}

func getenv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}

func getenvInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}
