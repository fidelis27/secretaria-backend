package postgres

import "testing"

func TestPostgresPlaceholders(t *testing.T) {
	if got, want := postgresPlaceholders(2, 3), "$2,$3,$4"; got != want {
		t.Fatalf("postgresPlaceholders() = %q, want %q", got, want)
	}
	if got := postgresPlaceholders(1, 0); got != "" {
		t.Fatalf("postgresPlaceholders() with zero count = %q, want empty", got)
	}
}
