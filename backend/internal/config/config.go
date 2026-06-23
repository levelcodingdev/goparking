package config

import (
	"fmt"
	"log"
	"os"
	"time"
)

type Config struct {
	DatabaseURL     string
	JWTSecret       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	FrontendOrigin  string
	CookieSecure    bool
}

func Load() Config {
	secret := os.Getenv("JWT_SECRET")
	databaseURL := os.Getenv("DATABASE_URL")
	frontendOrigin := os.Getenv("FRONTEND_ORIGIN")

	if frontendOrigin == "" {
		frontendOrigin = "http://localhost:5173"
	}

	if secret == "" {
		log.Fatal("JWT_SECRET missing")
	}

	if databaseURL == "" {
		log.Fatal("DATABASE_URL missing")
	}

	return Config{
		DatabaseURL:     databaseURL,
		JWTSecret:       secret,
		AccessTokenTTL:  15 * time.Minute,
		RefreshTokenTTL: 30 * 24 * time.Hour,
		FrontendOrigin:  frontendOrigin,
		CookieSecure:    os.Getenv("COOKIE_SECURE") == "true",
	}
}

func (c Config) Addr() string {
	return fmt.Sprintf(":%s", envOrDefault("PORT", "8080"))
}

func envOrDefault(key string, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
