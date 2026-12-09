package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type Config struct {
	Port                     int
	AppEnv                   string
	DBHost                   string
	DBPort                   int
	DBName                   string
	DBUser                   string
	DBPass                   string
	DBSSLMode                string
	OIDCIssuer               string
	OIDCAudience             string
	AuthRequireVerifiedEmail bool
	RateLimitPerMinute       int
	BootstrapSuperAdminEmail string
	JobQueueEnabled          bool
	JobQueueWorkers          int
	JobQueueBuffer           int
	JobCronSchedule          string
	JobCronTimezone          string
}

func Load() (Config, error) {
	port, err := envInt("PORT", 3333)
	if err != nil {
		return Config{}, err
	}

	dbPort, err := envInt("DB_PORT", 5432)
	if err != nil {
		return Config{}, err
	}

	appEnv := envString("APP_ENV", "development")
	defaultSSLMode := "disable"
	if strings.EqualFold(appEnv, "production") {
		defaultSSLMode = "require"
	}
	dbSSLMode := strings.ToLower(envString("DB_SSL_MODE", defaultSSLMode))
	if dbSSLMode != "disable" && dbSSLMode != "require" && dbSSLMode != "verify-ca" && dbSSLMode != "verify-full" {
		return Config{}, fmt.Errorf("DB_SSL_MODE must be one of disable, require, verify-ca, or verify-full")
	}
	authRequireVerifiedEmail, err := envBool("AUTH_REQUIRE_VERIFIED_EMAIL", strings.EqualFold(appEnv, "production"))
	if err != nil {
		return Config{}, err
	}
	rateLimitPerMinute, err := envInt("RATE_LIMIT_PER_MINUTE", 120)
	if err != nil {
		return Config{}, err
	}
	if rateLimitPerMinute < 1 {
		return Config{}, fmt.Errorf("RATE_LIMIT_PER_MINUTE must be greater than zero")
	}
	jobQueueEnabled, err := envBool("JOB_QUEUE_ENABLED", false)
	if err != nil {
		return Config{}, err
	}
	jobQueueWorkers, err := envInt("JOB_QUEUE_WORKERS", 2)
	if err != nil {
		return Config{}, err
	}
	if jobQueueWorkers < 1 {
		return Config{}, fmt.Errorf("JOB_QUEUE_WORKERS must be greater than zero")
	}
	jobQueueBuffer, err := envInt("JOB_QUEUE_BUFFER", 100)
	if err != nil {
		return Config{}, err
	}
	if jobQueueBuffer < 1 {
		return Config{}, fmt.Errorf("JOB_QUEUE_BUFFER must be greater than zero")
	}

	return Config{
		Port:                     port,
		AppEnv:                   appEnv,
		DBHost:                   os.Getenv("DB_HOST"),
		DBPort:                   dbPort,
		DBName:                   os.Getenv("DB_NAME"),
		DBUser:                   os.Getenv("DB_USER"),
		DBPass:                   os.Getenv("DB_PASSWORD"),
		DBSSLMode:                dbSSLMode,
		OIDCIssuer:               os.Getenv("OIDC_ISSUER"),
		OIDCAudience:             envString("OIDC_AUDIENCE", "authenticated"),
		AuthRequireVerifiedEmail: authRequireVerifiedEmail,
		RateLimitPerMinute:       rateLimitPerMinute,
		BootstrapSuperAdminEmail: strings.TrimSpace(os.Getenv("BOOTSTRAP_SUPER_ADMIN_EMAIL")),
		JobQueueEnabled:          jobQueueEnabled,
		JobQueueWorkers:          jobQueueWorkers,
		JobQueueBuffer:           jobQueueBuffer,
		JobCronSchedule:          strings.TrimSpace(envString("JOB_CRON_SCHEDULE", "0 * * * *")),
		JobCronTimezone:          strings.TrimSpace(envString("JOB_CRON_TIMEZONE", "UTC")),
	}, nil
}

func envString(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}

func envInt(name string, fallback int) (int, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer: %w", name, err)
	}
	return parsed, nil
}

func envBool(name string, fallback bool) (bool, error) {
	value := os.Getenv(name)
	if value == "" {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("%s must be boolean: %w", name, err)
	}
	return parsed, nil
}
