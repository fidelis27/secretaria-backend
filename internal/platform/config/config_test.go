package config

import "testing"

func TestLoadAuthRequireVerifiedEmailDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_REQUIRE_VERIFIED_EMAIL", "")

	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if !config.AuthRequireVerifiedEmail {
		t.Fatal("email verification must be required by default in production")
	}

	t.Setenv("APP_ENV", "development")
	config, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.AuthRequireVerifiedEmail {
		t.Fatal("email verification should default to optional outside production")
	}
}

func TestLoadAuthRequireVerifiedEmailCanBeConfigured(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("AUTH_REQUIRE_VERIFIED_EMAIL", "false")

	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.AuthRequireVerifiedEmail {
		t.Fatal("expected AUTH_REQUIRE_VERIFIED_EMAIL=false to disable the missing-claim requirement")
	}

	t.Setenv("AUTH_REQUIRE_VERIFIED_EMAIL", "not-a-bool")
	if _, err := Load(); err == nil {
		t.Fatal("invalid AUTH_REQUIRE_VERIFIED_EMAIL value should be rejected")
	}
}

func TestLoadDatabaseSSLModeDefaultsAndValidation(t *testing.T) {
	t.Setenv("DB_SSL_MODE", "")
	t.Setenv("APP_ENV", "development")
	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.DBPort != 5432 || config.DBSSLMode != "disable" {
		t.Fatalf("unexpected development database defaults: port=%d sslmode=%q", config.DBPort, config.DBSSLMode)
	}

	t.Setenv("APP_ENV", "production")
	config, err = Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.DBSSLMode != "require" {
		t.Fatalf("expected production sslmode require, got %q", config.DBSSLMode)
	}

	t.Setenv("DB_SSL_MODE", "invalid")
	if _, err := Load(); err == nil {
		t.Fatal("invalid DB_SSL_MODE should be rejected")
	}
}

func TestLoadRejectsInvalidRateLimit(t *testing.T) {
	t.Setenv("RATE_LIMIT_PER_MINUTE", "0")
	if _, err := Load(); err == nil {
		t.Fatal("zero RATE_LIMIT_PER_MINUTE should be rejected")
	}
}

func TestLoadJobQueueDefaults(t *testing.T) {
	t.Setenv("JOB_QUEUE_ENABLED", "")
	t.Setenv("JOB_QUEUE_WORKERS", "")
	t.Setenv("JOB_QUEUE_BUFFER", "")

	config, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if config.JobQueueEnabled {
		t.Fatal("job queue should be disabled by default")
	}
	if config.JobQueueWorkers != 2 {
		t.Fatalf("expected 2 workers, got %d", config.JobQueueWorkers)
	}
	if config.JobQueueBuffer != 100 {
		t.Fatalf("expected buffer size 100, got %d", config.JobQueueBuffer)
	}
}

func TestLoadRejectsInvalidJobQueueSettings(t *testing.T) {
	for _, test := range []struct {
		name  string
		key   string
		value string
	}{
		{name: "workers", key: "JOB_QUEUE_WORKERS", value: "0"},
		{name: "buffer", key: "JOB_QUEUE_BUFFER", value: "0"},
		{name: "enabled", key: "JOB_QUEUE_ENABLED", value: "invalid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv(test.key, test.value)
			if _, err := Load(); err == nil {
				t.Fatalf("%s=%q should be rejected", test.key, test.value)
			}
		})
	}
}
