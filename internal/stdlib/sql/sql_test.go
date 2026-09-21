package sql_test

import (
	"strings"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/runtime"
	customsql "github.com/ju4n97/stargo/internal/stdlib/sql"
)

// TestSQL_ModuleExports verifies the presence of all dialect constructors
// both under the sql namespace struct and as direct module exports.
func TestSQL_ModuleExports(t *testing.T) {
	t.Parallel()

	mod := customsql.Module()

	// Verify direct exports
	directSymbols := []string{"sql", "postgres", "sqlserver", "sqlite", "mysql"}
	for _, sym := range directSymbols {
		if _, ok := mod[sym]; !ok {
			t.Errorf("module missing direct export %q", sym)
		}
	}

	// Verify attributes on the sql namespace struct
	sqlVal, ok := mod["sql"]
	if !ok {
		t.Fatal("expected 'sql' export in module")
	}

	sqlStruct, ok := sqlVal.(*starlarkstruct.Struct)
	if !ok {
		t.Fatalf("expected *starlarkstruct.Struct, got %T", sqlVal)
	}

	methods := []string{"postgres", "sqlserver", "sqlite", "mysql"}
	for _, method := range methods {
		attr, err := sqlStruct.Attr(method)
		if err != nil || attr == nil {
			t.Errorf("sql struct missing dialect %q", method)
		}
	}
}

// TestSQL_DialectConnect verifies connection pool initialization on dialect constructors.
func TestSQL_DialectConnect(t *testing.T) {
	t.Parallel()

	mod := customsql.Module()
	sqliteVal := mod["sqlite"].(*customsql.DialectValue)
	connectFn, err := sqliteVal.Attr("connect")
	if err != nil || connectFn == nil {
		t.Fatalf("sqlite missing .connect method: %v", err)
	}

	thread := &starlark.Thread{Name: "test"}
	kwargs := []starlark.Tuple{
		{starlark.String("url"), starlark.String("file:memdb1?mode=memory&cache=shared")},
		{starlark.String("max_open"), starlark.MakeInt(1)},
	}

	res, err := connectFn.(starlark.Callable).CallInternal(thread, nil, kwargs)
	if err != nil {
		t.Fatalf("connect unexpected error: %v", err)
	}
	if res.Type() != "DB" {
		t.Errorf("Type() = %q, want 'DB'", res.Type())
	}
}

// TestSQL_Integration verifies loading @std//sql.star via direct dialect imports and executing queries on SQLite.
func TestSQL_Integration(t *testing.T) {
	t.Parallel()

	scripts := map[string]string{
		"main.star": `
load("@std//sql.star", "sqlite")

db = sqlite.connect(url = "file:inttest?mode=memory&cache=shared", max_open = 1)

db.exec("CREATE TABLE users (id INTEGER PRIMARY KEY, username TEXT)")
db.exec("INSERT INTO users (id, username) VALUES (:id, :username)", id = 101, username = "jane")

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

	if got := globals["username"].(starlark.String).GoString(); got != "jane" {
		t.Errorf("username = %q, want 'jane'", got)
	}
	if got := bool(globals["tx_res"].(starlark.Bool)); !got {
		t.Errorf("tx_res = false, want true")
	}
	if got := globals["updated_name"].(starlark.String).GoString(); got != "bob" {
		t.Errorf("updated_name = %q, want 'bob'", got)
	}
}
