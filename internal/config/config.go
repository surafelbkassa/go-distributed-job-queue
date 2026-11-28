package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	RedisAddr string
	HTTPAddr  string

	Workers     int
	Lease       time.Duration // how long a worker owns a job before it can be reclaimed
	JobTimeout  time.Duration // must be shorter than Lease
	MaxAttempts int
	BackoffBase time.Duration
	BackoffMax  time.Duration
}

func Load() Config {
	return Config{
		RedisAddr: getString("REDIS_ADDR", "localhost:6379"),
		HTTPAddr:  getString("HTTP_ADDR", ":8080"),

		Workers:     getInt("WORKERS", 5),
		Lease:       getDuration("LEASE", 60*time.Second),
		JobTimeout:  getDuration("JOB_TIMEOUT", 30*time.Second),
		MaxAttempts: getInt("MAX_ATTEMPTS", 3),
		BackoffBase: getDuration("BACKOFF_BASE", 2*time.Second),
		BackoffMax:  getDuration("BACKOFF_MAX", 5*time.Minute),
	}
}

func getString(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func getInt(key string, def int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return n
		}
	}
	return def
}

func getDuration(key string, def time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil && d > 0 {
			return d
		}
	}
	return def
}
