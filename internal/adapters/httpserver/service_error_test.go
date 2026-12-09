package httpserver

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	apperrors "github.com/fidelis27/secretaria-backend/internal/platform/errors"
	"github.com/jackc/pgx/v5/pgconn"
)

func TestWriteServiceErrorMapsDatabaseFailures(t *testing.T) {
	tests := []struct {
		name        string
		err         error
		wantStatus  int
		wantMessage string
	}{
		{
			name:        "duplicate email",
			err:         fmt.Errorf("create user: %w", &pgconn.PgError{Code: "23505", Message: "duplicate key value violates unique constraint \"users_email_key\""}),
			wantStatus:  http.StatusConflict,
			wantMessage: apperrors.ErrDuplicateEmail.Error(),
		},
		{
			name:        "duplicate membership",
			err:         fmt.Errorf("create membership: %w", &pgconn.PgError{Code: "23505", Message: "duplicate key value violates unique constraint"}),
			wantStatus:  http.StatusConflict,
			wantMessage: apperrors.ErrDuplicateMembership.Error(),
		},
		{
			name:        "foreign key",
			err:         fmt.Errorf("create enrollment: %w", &pgconn.PgError{Code: "23503", Message: "insert or update on table violates foreign key constraint"}),
			wantStatus:  http.StatusUnprocessableEntity,
			wantMessage: apperrors.ErrForeignKeyViolation.Error(),
		},
		{
			name:        "database unavailable",
			err:         fmt.Errorf("ping PostgreSQL: %w", apperrors.ErrDatabaseUnavailable),
			wantStatus:  http.StatusFailedDependency,
			wantMessage: apperrors.ErrDatabaseUnavailable.Error(),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			writeServiceError(recorder, test.err, "fallback")

			if recorder.Code != test.wantStatus {
				t.Fatalf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if recorder.Body.String() != "{\"error\":\""+test.wantMessage+"\"}\n" {
				t.Fatalf("body = %q", recorder.Body.String())
			}
		})
	}
}
