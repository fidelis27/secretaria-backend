package postgres

import (
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestIsDuplicateGroupNameChecksConstraint(t *testing.T) {
	if !isDuplicateGroupName(&pgconn.PgError{Code: "23505", ConstraintName: "uq_groups_institution_name"}) {
		t.Fatal("expected the group-name unique constraint to be recognized")
	}
	if isDuplicateGroupName(&pgconn.PgError{Code: "23505", ConstraintName: "member_groups_pkey"}) {
		t.Fatal("membership duplicates must not be classified as duplicate group names")
	}
	if isDuplicateGroupName(&pgconn.PgError{Code: "23503", ConstraintName: "uq_groups_institution_name"}) {
		t.Fatal("foreign-key violations must not be classified as duplicate group names")
	}
}
