// Package config reads settings from environment variables, with defaults
// that match docker-compose.yml.
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	HTTPAddr    string
	CORSOrigin  string
	DatabaseURL string
	AMQPURL     string

	MaxAttempts       int
	RetryDelay        time.Duration
	WorkerConcurrency int

	SenderFailRate float64
	SenderLatency  time.Duration

	CBFailureThreshold    int
	CBOpenTimeout         time.Duration
	CBHalfOpenMaxRequests int
}

func Load() Config {
	return Config{
		HTTPAddr:    str("HTTP_ADDR", ":8090"),
		CORSOrigin:  str("CORS_ORIGIN", "http://localhost:3000"),
		DatabaseURL: str("DATABASE_URL", "postgres://notify:notify@localhost:5434/notify?sslmode=disable"),
		AMQPURL:     str("AMQP_URL", "amqp://guest:guest@localhost:5673/"),

		MaxAttempts:       integer("MAX_ATTEMPTS", 5),
		RetryDelay:        duration("RETRY_DELAY", 5*time.Second),
		WorkerConcurrency: integer("WORKER_CONCURRENCY", 4),

		SenderFailRate: float("SENDER_FAIL_RATE", 0),
		SenderLatency:  duration("SENDER_LATENCY", 100*time.Millisecond),

		CBFailureThreshold:    integer("CB_FAILURE_THRESHOLD", 5),
		CBOpenTimeout:         duration("CB_OPEN_TIMEOUT", 15*time.Second),
		CBHalfOpenMaxRequests: integer("CB_HALF_OPEN_MAX_REQUESTS", 1),
	}
}

func str(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func integer(key string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(key)); err == nil {
		return v
	}
	return def
}

func float(key string, def float64) float64 {
	if v, err := strconv.ParseFloat(os.Getenv(key), 64); err == nil {
		return v
	}
	return def
}

func duration(key string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(key)); err == nil {
		return v
	}
	return def
}
