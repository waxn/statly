// Package config loads Statly server configuration from the environment.
package config

import (
	"os"
	"strconv"
	"strings"
)

// Config holds all server configuration. Fields grow as milestones land
// (database, secret key, retention); for now only the listen address is used.
type Config struct {
	// ListenAddr is the host:port the HTTP server binds to.
	ListenAddr string
	// Domain is the public domain the server is served on (used by Caddy/CORS).
	Domain string
	// DatabaseURL is the Postgres/Timescale connection string.
	DatabaseURL string
	// SecretKey seeds app-layer encryption and session signing (used from M8).
	SecretKey string
	// AdminEmail/AdminPassword bootstrap the first admin account on first run
	// when no admin exists yet. Ignored once an admin exists.
	AdminEmail    string
	AdminPassword string
	// RetentionDays is how long time-series data is kept. 0 disables purging.
	RetentionDays int
}

// Load reads configuration from environment variables, applying defaults.
func Load() Config {
	return Config{
		ListenAddr:    getenv("STATLY_LISTEN_ADDR", ":8080"),
		Domain:        getenv("STATLY_DOMAIN", "localhost"),
		DatabaseURL:   os.Getenv("DATABASE_URL"),
		SecretKey:     os.Getenv("STATLY_SECRET_KEY"),
		AdminEmail:    os.Getenv("STATLY_ADMIN_EMAIL"),
		AdminPassword: os.Getenv("STATLY_ADMIN_PASSWORD"),
		RetentionDays: parseRetentionDays(getenv("STATLY_RETENTION", "90d")),
	}
}

// parseRetentionDays parses values like "90d", "12w", "6" (days). Returns 0
// (no purging) for unrecognized input.
func parseRetentionDays(s string) int {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" || s == "0" {
		return 0
	}
	mult := 1
	switch {
	case strings.HasSuffix(s, "d"):
		s = strings.TrimSuffix(s, "d")
	case strings.HasSuffix(s, "w"):
		s, mult = strings.TrimSuffix(s, "w"), 7
	case strings.HasSuffix(s, "y"):
		s, mult = strings.TrimSuffix(s, "y"), 365
	}
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 0 {
		return 0
	}
	return n * mult
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
