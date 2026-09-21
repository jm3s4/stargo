package sql_test

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	customsql "github.com/ju4n97/stargo/internal/stdlib/sql"
)

// TestSQL_ModuleExports verifies the presence of connect and all dialect constructors on the sql module.
func TestSQL_ModuleExports(t *testing.T) {
	t.Parallel()

	mod := customsql.Module()
	sqlVal, ok := mod["sql"]
	if !ok {
		t.Fatal("expected 'sql' export in module")
	}

	sqlStruct, ok := sqlVal.(*starlarkstruct.Struct)
	if !ok {
		t.Fatalf("expected *starlarkstruct.Struct, got %T", sqlVal)
	}

	methods := []string{"connect", "postgres", "sqlserver", "sqlite", "mysql"}
	for _, method := range methods {
		attr, err := sqlStruct.Attr(method)
		if err != nil || attr == nil {
			t.Errorf("sql struct missing method %q", method)
		}
	}
}

// TestSQL_Connect verifies generic driver connection and pool parameter configuration.
func TestSQL_Connect(t *testing.T) {
	t.Parallel()

	mod := customsql.Module()
	sqlStruct := mod["sql"].(*starlarkstruct.Struct)
	connectFn, _ := sqlStruct.Attr("connect")
	thread := &starlark.Thread{Name: "test"}

	t.Run("valid sqlite in-memory connection", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.String("sqlite")}
		kwargs := []starlark.Tuple{
			{starlark.String("url"), starlark.String("file:memdb1?mode=memory&cache=shared")},
			{starlark.String("max_open"), starlark.MakeInt(1)},
		}

		res, err := connectFn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err != nil {
			t.Fatalf("connect unexpected error: %v", err)
		}
		if res.Type() != "DB" {
			t.Errorf("Type() = %q, want 'DB'", res.Type())
		}
	})

	t.Run("unsupported driver", func(t *testing.T) {
		t.Parallel()

		args := starlark.Tuple{starlark.String("oracle")}
		kwargs := []starlark.Tuple{{starlark.String("url"), starlark.String("oracle://test")}}

		_, err := connectFn.(starlark.Callable).CallInternal(thread, args, kwargs)
		if err == nil {
			t.Fatal("expected error on unsupported driver, got nil")
		}
	})
}

// TestSQL_Integration verifies loading @std//sql.star via the sql namespace and executing queries on SQLite.
func TestSQL_Integration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//sql.star", "sql")

db = sql.sqlite(url = "file:inttest?mode=memory&cache=shared", max_open = 1)

db.exec("CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT)")
db.exec("INSERT INTO users (id, username) VALUES (:id, :username)", id = 101, username = "alice")

user = db.query_one("SELECT * FROM users WHERE id = :id", id = 101)
username = user["username"]

def transfer(tx):
    tx.exec("UPDATE users SET username = :name WHERE id = :id", name = "bob", id = 101)
    return True

tx_res = db.tx(transfer)
updated_user = db.query_one("SELECT * FROM users WHERE id = :id", id = 101)
updated_name = updated_user["username"]
`,
	}

	engine := runtime.NewEngine(
		runtime.WithProjectRoot("/"),
		runtime.WithFileReader(func(path string) ([]byte, error) {
			clean := strings.TrimPrefix(path, "/")
			return []byte(scripts[clean]), nil
		}),
		runtime.WithStdModule("sql", customsql.Module()),
	)

	globals, err := engine.Load("//main.star")
	if err != nil {
		t.Fatalf("engine.Load error: %v", err)
	}

	if got := globals["username"].(starlark.String).GoString(); got != "alice" {
		t.Errorf("username = %q, want 'alice'", got)
	}
	if got := bool(globals["tx_res"].(starlark.Bool)); !got {
		t.Errorf("tx_res = false, want true")
	}
	if got := globals["updated_name"].(starlark.String).GoString(); got != "bob" {
		t.Errorf("updated_name = %q, want 'bob'", got)
	}
}
