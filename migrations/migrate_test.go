package migrations

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

var emailLiteralPattern = regexp.MustCompile(`[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}`)

func TestSkipsHistoricalSeedMigrationsInProductionPath(t *testing.T) {
	for _, version := range []string{
		"004_seed_demo_super_admin.sql",
		"006_seed_demo_institution.sql",
		"007_promote_owner_super_admin.sql",
	} {
		if !skippedProductionMigrations[version] {
			t.Fatalf("version %q should be skipped from production migrations", version)
		}

	}
	if skippedProductionMigrations["008_cleanup_legacy_dev_seeds.sql"] {
		t.Fatal("cleanup migration must remain in the production path")
	}
}

func TestNewMigrationsDoNotContainEmailLiterals(t *testing.T) {
	legacyEmailMigrations := map[string]bool{
		"004_seed_demo_super_admin.sql":     true,
		"007_promote_owner_super_admin.sql": true,
		"008_cleanup_legacy_dev_seeds.sql":  true,
	}
	entries, err := fs.Glob(Files, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		if legacyEmailMigrations[name] {
			continue
		}
		contents, err := Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if match := emailLiteralPattern.Find(contents); match != nil {
			t.Errorf("migration %s contains a literal email address", name)
		}
	}
}

func TestMigrationsDoNotContainMySQLSpecificDDL(t *testing.T) {
	entries, err := fs.Glob(Files, "*.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range entries {
		contents, err := Files.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		for _, unsupported := range []string{"ENGINE=InnoDB", "AUTO_INCREMENT", "ON UPDATE CURRENT_TIMESTAMP", "`groups`"} {
			if strings.Contains(string(contents), unsupported) {
				t.Errorf("migration %s contains MySQL-specific syntax %q", name, unsupported)
			}
		}
	}
}

func TestSplitStatementsIgnoresSemicolonsInsideLiteralsAndComments(t *testing.T) {
	contents := `INSERT INTO audit_events (payload) VALUES ('{"note":"semicolon; inside string"}');
-- ignore semicolon ; in comments
INSERT INTO users (name) VALUES ('O''Brien; still one field');
/* block comment ; with semicolon */
SELECT 1;
CREATE FUNCTION set_updated_at() RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$;
SELECT 2;`
	statements := splitStatements(contents)
	want := []string{
		"INSERT INTO audit_events (payload) VALUES ('{\"note\":\"semicolon; inside string\"}')",
		"INSERT INTO users (name) VALUES ('O''Brien; still one field')",
		"SELECT 1",
		"CREATE FUNCTION set_updated_at() RETURNS TRIGGER\nLANGUAGE plpgsql\nAS $$\nBEGIN\n    NEW.updated_at = CURRENT_TIMESTAMP;\n    RETURN NEW;\nEND;\n$$",
		"SELECT 2",
	}
	if len(statements) != len(want) {
		t.Fatalf("splitStatements() returned %d statements, want %d: %#v", len(statements), len(want), statements)
	}
	for i := range want {
		if statements[i] != want[i] {
			t.Fatalf("statement %d = %q, want %q", i, statements[i], want[i])
		}
	}
}
