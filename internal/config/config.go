package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port     int
	DBHost   string
	DBPort   int
	DBUser   string
	DBPass   string
	DBName   string
	SSLMode  string

	// DB pool/tuning
	DBMaxOpenConns           int
	DBMaxIdleConns           int
	DBConnMaxLifetimeMinutes int

	// HTTP/server timeouts (seconds)
	RequestTimeoutSeconds     int
	ReadHeaderTimeoutSeconds  int

	// Health/readiness timeouts (seconds)
	PingTimeoutSeconds        int
}

func LoadFromEnv() Config {
	return Config{
		Port:    getEnvInt("PORT", 8080),
		DBHost:  getEnv("DB_HOST", "localhost"),
		DBPort:  getEnvInt("DB_PORT", 5432),
		DBUser:  getEnv("DB_USER", "user"),
		DBPass:  getEnv("DB_PASSWORD", "password"),
		DBName:  getEnv("DB_NAME", "pr_service"),
		SSLMode: getEnv("DB_SSLMODE", "disable"),

		DBMaxOpenConns:           getEnvInt("DB_MAX_OPEN_CONNS", 10),
		DBMaxIdleConns:           getEnvInt("DB_MAX_IDLE_CONNS", 10),
		DBConnMaxLifetimeMinutes: getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 60),

		RequestTimeoutSeconds:    getEnvInt("HTTP_REQUEST_TIMEOUT_SEC", 60),
		ReadHeaderTimeoutSeconds: getEnvInt("HTTP_READ_HEADER_TIMEOUT_SEC", 5),
		PingTimeoutSeconds:       getEnvInt("HEALTH_PING_TIMEOUT_SEC", 5),
	}
}

func (c Config) PostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%d/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.SSLMode)
}

func (c Config) RequestTimeout() time.Duration {
	return time.Duration(c.RequestTimeoutSeconds) * time.Second
}

func (c Config) ReadHeaderTimeout() time.Duration {
	return time.Duration(c.ReadHeaderTimeoutSeconds) * time.Second
}

func (c Config) DBConnMaxLifetime() time.Duration {
	return time.Duration(c.DBConnMaxLifetimeMinutes) * time.Minute
}

func (c Config) PingTimeout() time.Duration {
	return time.Duration(c.PingTimeoutSeconds) * time.Second
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getEnvInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return def
}


