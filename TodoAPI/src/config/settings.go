package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Settings struct {
	Port          string
	MongoURI      string
	DBName        string
	JWTKey        string
	JWTExpiration time.Duration
	CookieSecure  bool
}

func LoadSettings() (Settings, error) {
	settings := Settings{
		Port:          strings.TrimSpace(os.Getenv("PORT")),
		MongoURI:      strings.TrimSpace(os.Getenv("MONGO_URI")),
		DBName:        strings.TrimSpace(os.Getenv("DB_NAME")),
		JWTKey:        strings.TrimSpace(os.Getenv("TOKENKEY")),
		JWTExpiration: 72 * time.Hour,
		CookieSecure:  false,
	}

	if settings.Port == "" {
		settings.Port = ":8080"
	}
	if settings.MongoURI == "" {
		return Settings{}, fmt.Errorf("MONGO_URI must be set")
	}
	if settings.DBName == "" {
		return Settings{}, fmt.Errorf("DB_NAME must be set")
	}
	if settings.JWTKey == "" {
		return Settings{}, fmt.Errorf("TOKENKEY must be set")
	}

	if value := strings.TrimSpace(os.Getenv("TOKENEXP")); value != "" {
		expiration, err := time.ParseDuration(value)
		if err != nil {
			return Settings{}, fmt.Errorf("TOKENEXP must be a valid duration: %w", err)
		}
		if expiration <= 0 {
			return Settings{}, fmt.Errorf("TOKENEXP must be greater than zero")
		}
		settings.JWTExpiration = expiration
	}

	if value := strings.TrimSpace(os.Getenv("COOKIE_SECURE")); value != "" {
		secure, err := strconv.ParseBool(value)
		if err != nil {
			return Settings{}, fmt.Errorf("COOKIE_SECURE must be true or false")
		}
		settings.CookieSecure = secure
	}

	return settings, nil
}
