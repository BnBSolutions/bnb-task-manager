// Package config reads the server configuration from environment variables.
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Config holds every setting the server needs.
type Config struct {
	Port        string
	DatabaseURL string
	// PublicURL is the address people open in the browser, e.g. https://tasks.example.com.
	// It is used to build invite links and Telegram links.
	PublicURL string
	Location  *time.Location
	// DayCapacityMinutes is how much planned work fits in one day before a warning shows.
	DayCapacityMinutes int
	// MorningSummaryHour is the local hour when the daily Telegram summary is sent.
	MorningSummaryHour int
	MaxUploadBytes     int64
	TelegramBotToken   string
	// TrustProxy says a reverse proxy (Caddy) sits in front and sets
	// X-Forwarded-For. Without it the header is ignored, so nobody can fake
	// their address to get around the login limit.
	TrustProxy bool

	// Bootstrap admin, created only when the database has no users yet.
	AdminEmail    string
	AdminPassword string
	AdminName     string
}

// Load reads the configuration and validates it.
func Load() (Config, error) {
	tzName := env("APP_TIMEZONE", "Europe/Chisinau")
	loc, err := time.LoadLocation(tzName)
	if err != nil {
		return Config{}, fmt.Errorf("APP_TIMEZONE %q: %w", tzName, err)
	}
	capacity, err := envInt("DAY_CAPACITY_MINUTES", 480)
	if err != nil {
		return Config{}, err
	}
	morning, err := envInt("MORNING_SUMMARY_HOUR", 11)
	if err != nil {
		return Config{}, err
	}
	if morning < 0 || morning > 23 {
		return Config{}, fmt.Errorf("MORNING_SUMMARY_HOUR must be 0-23")
	}
	maxMB, err := envInt("MAX_UPLOAD_MB", 25)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		Port:               env("PORT", "8080"),
		DatabaseURL:        os.Getenv("DATABASE_URL"),
		PublicURL:          strings.TrimRight(env("PUBLIC_URL", "http://localhost:8080"), "/"),
		Location:           loc,
		DayCapacityMinutes: capacity,
		MorningSummaryHour: morning,
		MaxUploadBytes:     int64(maxMB) << 20,
		TelegramBotToken:   os.Getenv("TELEGRAM_BOT_TOKEN"),
		TrustProxy:         env("TRUST_PROXY", "false") == "true",
		AdminEmail:         os.Getenv("ADMIN_EMAIL"),
		AdminPassword:      os.Getenv("ADMIN_PASSWORD"),
		AdminName:          env("ADMIN_NAME", "Admin"),
	}
	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL is required")
	}
	return cfg, nil
}

// SecureCookies reports whether cookies must be marked Secure (served over HTTPS).
func (c Config) SecureCookies() bool { return strings.HasPrefix(c.PublicURL, "https://") }

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func envInt(key string, fallback int) (int, error) {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("%s must be a number: %w", key, err)
	}
	return n, nil
}
