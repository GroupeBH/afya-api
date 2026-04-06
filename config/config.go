package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	App           AppConfig
	Server        ServerConfig
	Mongo         MongoConfig
	Redis         RedisConfig
	JWT           JWTConfig
	RateLimit     RateLimitConfig
	Cache         CacheConfig
	Notifications NotificationsConfig
}

type AppConfig struct {
	Name string
	Env  string
}

type ServerConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type MongoConfig struct {
	URI      string
	Database string
}

type RedisConfig struct {
	URL        string
	Addr       string
	Username   string
	Password   string
	DB         int
	TLSEnabled bool
}

type JWTConfig struct {
	AccessSecret  string
	RefreshSecret string
	AccessTTL     time.Duration
	RefreshTTL    time.Duration
}

type RateLimitConfig struct {
	Requests int
	Window   time.Duration
}

type CacheConfig struct {
	PatientTTL time.Duration
}

type NotificationsConfig struct {
	FCM FCMConfig
}

type FCMConfig struct {
	Enabled         bool
	ProjectID       string
	CredentialsFile string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	redisDB, err := getEnvAsInt("REDIS_DB", 0)
	if err != nil {
		return nil, err
	}

	redisTLSEnabled, err := getEnvAsBool("REDIS_TLS_ENABLED", false)
	if err != nil {
		return nil, err
	}

	readTimeout, err := getEnvAsDurationSeconds("SERVER_READ_TIMEOUT_SECONDS", 10)
	if err != nil {
		return nil, err
	}

	writeTimeout, err := getEnvAsDurationSeconds("SERVER_WRITE_TIMEOUT_SECONDS", 10)
	if err != nil {
		return nil, err
	}

	shutdownTimeout, err := getEnvAsDurationSeconds("SERVER_SHUTDOWN_TIMEOUT_SECONDS", 10)
	if err != nil {
		return nil, err
	}

	accessTTL, err := getEnvAsDurationMinutes("JWT_ACCESS_TTL_MINUTES", 15)
	if err != nil {
		return nil, err
	}

	refreshTTL, err := getEnvAsDurationHours("JWT_REFRESH_TTL_HOURS", 168)
	if err != nil {
		return nil, err
	}

	rateLimitRequests, err := getEnvAsInt("RATE_LIMIT_REQUESTS", 120)
	if err != nil {
		return nil, err
	}

	rateLimitWindow, err := getEnvAsDurationSeconds("RATE_LIMIT_WINDOW_SECONDS", 60)
	if err != nil {
		return nil, err
	}

	patientCacheTTL, err := getEnvAsDurationMinutes("PATIENT_CACHE_TTL_MINUTES", 5)
	if err != nil {
		return nil, err
	}

	fcmEnabled, err := getEnvAsBool("FCM_ENABLED", false)
	if err != nil {
		return nil, err
	}

	cfg := &Config{
		App: AppConfig{
			Name: getEnv("APP_NAME", "Afya"),
			Env:  getEnv("APP_ENV", "development"),
		},
		Server: ServerConfig{
			Port:            getEnv("PORT", "8080"),
			ReadTimeout:     readTimeout,
			WriteTimeout:    writeTimeout,
			ShutdownTimeout: shutdownTimeout,
		},
		Mongo: MongoConfig{
			URI:      getEnv("MONGODB_URI", "mongodb://localhost:27017"),
			Database: getEnv("MONGODB_DATABASE", "afya"),
		},
		Redis: RedisConfig{
			URL:        getEnv("REDIS_URL", ""),
			Addr:       getEnv("REDIS_ADDR", "localhost:6379"),
			Username:   getEnv("REDIS_USERNAME", ""),
			Password:   getEnv("REDIS_PASSWORD", ""),
			DB:         redisDB,
			TLSEnabled: redisTLSEnabled,
		},
		JWT: JWTConfig{
			AccessSecret:  getEnv("JWT_ACCESS_SECRET", "afya-access-secret-change-me"),
			RefreshSecret: getEnv("JWT_REFRESH_SECRET", "afya-refresh-secret-change-me"),
			AccessTTL:     accessTTL,
			RefreshTTL:    refreshTTL,
		},
		RateLimit: RateLimitConfig{
			Requests: rateLimitRequests,
			Window:   rateLimitWindow,
		},
		Cache: CacheConfig{
			PatientTTL: patientCacheTTL,
		},
		Notifications: NotificationsConfig{
			FCM: FCMConfig{
				Enabled:         fcmEnabled,
				ProjectID:       getEnv("FCM_PROJECT_ID", ""),
				CredentialsFile: getEnv("FCM_CREDENTIALS_FILE", ""),
			},
		},
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}

	return value
}

func getEnvAsInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}

	return parsed, nil
}

func getEnvAsBool(key string, fallback bool) (bool, error) {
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

func getEnvAsDurationSeconds(key string, fallback int) (time.Duration, error) {
	value, err := getEnvAsInt(key, fallback)
	if err != nil {
		return 0, err
	}

	return time.Duration(value) * time.Second, nil
}

func getEnvAsDurationMinutes(key string, fallback int) (time.Duration, error) {
	value, err := getEnvAsInt(key, fallback)
	if err != nil {
		return 0, err
	}

	return time.Duration(value) * time.Minute, nil
}

func getEnvAsDurationHours(key string, fallback int) (time.Duration, error) {
	value, err := getEnvAsInt(key, fallback)
	if err != nil {
		return 0, err
	}

	return time.Duration(value) * time.Hour, nil
}
