package sql_test

import (
	"strings"
	"testing"

	customsql "github.com/ju4n97/stargo/internal/stdlib/sql"
)

// TestCompile_Placeholders verifies compilation to native wire placeholders across all dialects.
func TestCompile_Placeholders(t *testing.T) {
	t.Parallel()

	query := "SELECT * FROM orders WHERE id = :id AND status = :status"
	params := map[string]any{"id": 42, "status": "shipped"}

	t.Run("postgres", func(t *testing.T) {
		t.Parallel()

		compiled, args, err := customsql.Compile(customsql.DialectPostgres, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT * FROM orders WHERE id = $1 AND status = $2" {
			t.Errorf("compiled = %q, want $1, $2 syntax", compiled)
		}
		if len(args) != 2 || args[0] != 42 || args[1] != "shipped" {
			t.Errorf("unexpected args: %v", args)
		}
	})

	t.Run("sqlserver", func(t *testing.T) {
		t.Parallel()

		compiled, args, err := customsql.Compile(customsql.DialectSQLServer, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT * FROM orders WHERE id = @p1 AND status = @p2" {
			t.Errorf("compiled = %q, want @p1, @p2 syntax", compiled)
		}
		if len(args) != 2 || args[0] != 42 || args[1] != "shipped" {
			t.Errorf("unexpected args: %v", args)
		}
	})

	t.Run("sqlite and mysql", func(t *testing.T) {
		t.Parallel()

		compiled, args, err := customsql.Compile(customsql.DialectSQLite, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT * FROM orders WHERE id = ? AND status = ?" {
			t.Errorf("compiled = %q, want ? syntax", compiled)
		}
		if len(args) != 2 {
			t.Errorf("args count = %d, want 2", len(args))
		}
	})
}

// TestCompile_TokenProtection ensures string literals, comments, and type casts are not rewritten.
func TestCompile_TokenProtection(t *testing.T) {
	t.Parallel()

	t.Run("preserves postgres double colon casts", func(t *testing.T) {
		t.Parallel()

		query := "SELECT payload::jsonb FROM events WHERE id = :id AND code = :code::text"
		params := map[string]any{"id": 1, "code": "audit"}

		compiled, _, err := customsql.Compile(customsql.DialectPostgres, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT payload::jsonb FROM events WHERE id = $1 AND code = $2::text" {
			t.Errorf("type cast modified: %q", compiled)
		}
	})

	t.Run("preserves string literals and comments", func(t *testing.T) {
		t.Parallel()

		query := "SELECT ':not_param', \":also_not\" -- :comment_token\nFROM users WHERE id = :id /* :block_comment */"
		params := map[string]any{"id": 100}

		compiled, args, err := customsql.Compile(customsql.DialectPostgres, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if !strings.Contains(compiled, "':not_param'") || !strings.Contains(compiled, "-- :comment_token") {
			t.Errorf("string literal or comment modified: %q", compiled)
		}
		if len(args) != 1 || args[0] != 100 {
			t.Errorf("args = %v, want [100]", args)
		}
	})
}

// TestCompile_ParameterReuse verifies repeated parameter references in positional dialects.
func TestCompile_ParameterReuse(t *testing.T) {
	t.Parallel()

	query := "SELECT * FROM transfers WHERE sender_id = :id OR receiver_id = :id"
	params := map[string]any{"id": 77}

	t.Run("reuses postgres positional placeholder", func(t *testing.T) {
		t.Parallel()

		compiled, args, err := customsql.Compile(customsql.DialectPostgres, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT * FROM transfers WHERE sender_id = $1 OR receiver_id = $1" {
			t.Errorf("compiled = %q, want reused $1", compiled)
		}
		if len(args) != 1 {
			t.Errorf("args count = %d, want 1", len(args))
		}
	})

	t.Run("reuses sqlserver positional placeholder", func(t *testing.T) {
		t.Parallel()

		compiled, args, err := customsql.Compile(customsql.DialectSQLServer, query, params)
		if err != nil {
			t.Fatalf("unexpected compile error: %v", err)
		}
		if compiled != "SELECT * FROM transfers WHERE sender_id = @p1 OR receiver_id = @p1" {
			t.Errorf("compiled = %q, want reused @p1", compiled)
		}
		if len(args) != 1 {
			t.Errorf("args count = %d, want 1", len(args))
		}
	})
}

// TestCompile_MissingParameter verifies error reporting when a query references an undeclared parameter.
func TestCompile_MissingParameter(t *testing.T) {
	t.Parallel()

	query := "SELECT * FROM accounts WHERE id = :id AND tenant = :tenant"
	params := map[string]any{"id": 1}

	_, _, err := customsql.Compile(customsql.DialectPostgres, query, params)
	if err == nil {
		t.Fatal("expected error on missing parameter, got nil")
	}
	if !strings.Contains(err.Error(), "missing query parameter :tenant") {
		t.Errorf("unexpected error message: %v", err)
	}
}
