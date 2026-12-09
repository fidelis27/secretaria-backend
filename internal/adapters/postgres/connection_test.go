package postgres

import (
	"net/url"
	"testing"

	"github.com/fidelis27/secretaria-backend/internal/platform/config"
)

func TestDataSourceNameEncodesCredentialsAndTLSMode(t *testing.T) {
	dsn := dataSourceName(config.Config{
		DBHost:    "db.example.com",
		DBPort:    15432,
		DBName:    "school",
		DBUser:    "user@example.com",
		DBPass:    "password:/?#",
		DBSSLMode: "require",
	})
	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	username := parsed.User.Username()
	password, ok := parsed.User.Password()
	if !ok || username != "user@example.com" || password != "password:/?#" {
		t.Fatalf("unexpected encoded credentials: %v", parsed.User)
	}
	if parsed.Host != "db.example.com:15432" || parsed.Path != "/school" {
		t.Fatalf("unexpected database endpoint: %s", dsn)
	}
	if parsed.Query().Get("sslmode") != "require" {
		t.Fatalf("unexpected sslmode in DSN: %s", dsn)
	}
}
