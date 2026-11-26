package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const maxRefreshTokenTTL = 7 * 24 * time.Hour

type Config struct {
	Environment     string
	HTTPAddr        string
	DatabaseURL     string
	JWTSecret       string
	JWTIssuer       string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	CookieSecure    bool
	TrustedProxies  []string
	AllowedOrigins  []string
	ShutdownTimeout time.Duration
	MinIOEndpoint   string
	MinIOBucket     string
	MinIOAccessKey  string
	MinIOSecretKey  string
	MinIOSecure     bool
	KafkaBrokers    []string
	KafkaGroup      string
}

func Load() (Config, error) {
	cfg := Config{
		Environment:     env("APP_ENV", "development"),
		HTTPAddr:        env("HTTP_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		JWTSecret:       os.Getenv("JWT_SECRET"),
		JWTIssuer:       env("JWT_ISSUER", "niko-core"),
		AccessTokenTTL:  30 * time.Minute,
		RefreshTokenTTL: maxRefreshTokenTTL,
		ShutdownTimeout: 10 * time.Second,
		MinIOEndpoint:   strings.TrimSpace(os.Getenv("MINIO_ENDPOINT")),
		MinIOBucket:     env("MINIO_BUCKET", "synthetic-kim"),
		MinIOAccessKey:  os.Getenv("MINIO_ACCESS_KEY"),
		MinIOSecretKey:  os.Getenv("MINIO_SECRET_KEY"),
		KafkaBrokers:    commaSeparated(os.Getenv("KAFKA_BROKERS")),
		KafkaGroup:      env("KAFKA_PROCTOR_GROUP", "niko-core-proctoring"),
	}

	var err error
	if cfg.AccessTokenTTL, err = duration("ACCESS_TOKEN_TTL", cfg.AccessTokenTTL); err != nil {
		return Config{}, err
	}
	if cfg.RefreshTokenTTL, err = duration("REFRESH_TOKEN_TTL", cfg.RefreshTokenTTL); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = duration("SHUTDOWN_TIMEOUT", cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.CookieSecure, err = boolean("COOKIE_SECURE", cfg.Environment == "production"); err != nil {
		return Config{}, err
	}
	if cfg.MinIOSecure, err = boolean("MINIO_SECURE", cfg.Environment == "production"); err != nil {
		return Config{}, err
	}
	if cfg.MinIOEndpoint != "" && (cfg.MinIOAccessKey == "" || cfg.MinIOSecretKey == "") {
		return Config{}, errors.New("MINIO_ACCESS_KEY and MINIO_SECRET_KEY are required with MINIO_ENDPOINT")
	}
	cfg.TrustedProxies = commaSeparated(os.Getenv("TRUSTED_PROXIES"))
	cfg.AllowedOrigins = commaSeparated(os.Getenv("CORS_ALLOWED_ORIGINS"))
	if cfg.Environment == "development" && len(cfg.AllowedOrigins) == 0 {
		cfg.AllowedOrigins = []string{"http://localhost:5173"}
	}

	if cfg.DatabaseURL == "" {
		return Config{}, errors.New("DATABASE_URL is required")
	}
	if len(cfg.JWTSecret) < 32 {
		return Config{}, errors.New("JWT_SECRET must contain at least 32 characters")
	}
	if cfg.AccessTokenTTL <= 0 || cfg.RefreshTokenTTL <= 0 {
		return Config{}, errors.New("token TTL values must be positive")
	}
	if cfg.RefreshTokenTTL > maxRefreshTokenTTL {
		return Config{}, errors.New("REFRESH_TOKEN_TTL must not exceed 168h")
	}
	return cfg, nil
}

func commaSeparated(raw string) []string {
	var values []string
	for _, value := range strings.Split(raw, ",") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}

func env(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func duration(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}

func boolean(key string, fallback bool) (bool, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("parse %s: %w", key, err)
	}
	return parsed, nil
}
