package migrations

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed *.sql
var Files embed.FS

var skippedProductionMigrations = map[string]bool{
	"004_seed_demo_super_admin.sql":     true,
	"006_seed_demo_institution.sql":     true,
	"007_promote_owner_super_admin.sql": true,
}

func Apply(ctx context.Context, database *sql.DB) error {
	if _, err := database.ExecContext(ctx, `
CREATE TABLE IF NOT EXISTS schema_migrations (
    version VARCHAR(255) NOT NULL PRIMARY KEY,
    applied_at TIMESTAMPTZ NOT NULL DEFAULT CURRENT_TIMESTAMP
)`); err != nil {
		return fmt.Errorf("create schema_migrations: %w", err)
	}

	entries, err := fs.Glob(Files, "*.sql")
	if err != nil {
		return fmt.Errorf("list migration files: %w", err)
	}
	sort.Strings(entries)

	for _, entry := range entries {
		if skippedProductionMigrations[entry] {
			continue
		}
		var applied bool
		if err := database.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version = $1)", entry).Scan(&applied); err != nil {
			return fmt.Errorf("check migration %s: %w", entry, err)
		}
		if applied {
			continue
		}

		contents, err := Files.ReadFile(entry)
		if err != nil {
			return fmt.Errorf("read migration %s: %w", entry, err)
		}
		transaction, err := database.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("begin migration %s: %w", entry, err)
		}
		for _, statement := range splitStatements(string(contents)) {
			if _, err := transaction.ExecContext(ctx, statement); err != nil {
				_ = transaction.Rollback()
				return fmt.Errorf("apply migration %s: %w", entry, err)
			}
		}
		if _, err := transaction.ExecContext(ctx, "INSERT INTO schema_migrations (version) VALUES ($1)", entry); err != nil {
			_ = transaction.Rollback()
			return fmt.Errorf("record migration %s: %w", entry, err)
		}
		if err := transaction.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", entry, err)
		}
	}
	return nil
}

func splitStatements(contents string) []string {
	var statements []string
	var current strings.Builder
	inSingleQuote := false
	inDoubleQuote := false
	inBacktickQuote := false
	dollarQuote := ""
	inLineComment := false
	inBlockComment := false

	for i := 0; i < len(contents); i++ {
		ch := contents[i]
		next := byte(0)
		if i+1 < len(contents) {
			next = contents[i+1]
		}

		switch {
		case dollarQuote != "":
			if strings.HasPrefix(contents[i:], dollarQuote) {
				current.WriteString(dollarQuote)
				i += len(dollarQuote) - 1
				dollarQuote = ""
			} else {
				current.WriteByte(ch)
			}
		case inLineComment:
			if ch == '\n' {
				inLineComment = false
			}
		case inBlockComment:
			if ch == '*' && next == '/' {
				i++
				inBlockComment = false
			}
		case inSingleQuote:
			current.WriteByte(ch)
			if ch == '\'' {
				if next == '\'' {
					current.WriteByte(next)
					i++
				} else {
					inSingleQuote = false
				}
			}
		case inDoubleQuote:
			current.WriteByte(ch)
			if ch == '"' {
				if next == '"' {
					current.WriteByte(next)
					i++
				} else {
					inDoubleQuote = false
				}
			}
		case inBacktickQuote:
			current.WriteByte(ch)
			if ch == '`' {
				if next == '`' {
					current.WriteByte(next)
					i++
				} else {
					inBacktickQuote = false
				}
			}
		case ch == '-' && next == '-':
			i++
			inLineComment = true
		case ch == '/' && next == '*':
			i++
			inBlockComment = true
		case ch == '#':
			inLineComment = true
		case ch == '\'':
			current.WriteByte(ch)
			inSingleQuote = true
		case ch == '"':
			current.WriteByte(ch)
			inDoubleQuote = true
		case ch == '`':
			current.WriteByte(ch)
			inBacktickQuote = true
		case ch == '$':
			tagEnd := strings.IndexByte(contents[i+1:], '$')
			if tagEnd >= 0 {
				tag := contents[i : i+tagEnd+2]
				if strings.Trim(tag[1:len(tag)-1], "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_") == "" {
					current.WriteString(tag)
					i += len(tag) - 1
					dollarQuote = tag
					break
				}
			}
			current.WriteByte(ch)
		case ch == ';':
			if statement := strings.TrimSpace(current.String()); statement != "" {
				statements = append(statements, statement)
			}
			current.Reset()
		default:
			current.WriteByte(ch)
		}
	}

	if statement := strings.TrimSpace(current.String()); statement != "" {
		statements = append(statements, statement)
	}
	return statements
}
