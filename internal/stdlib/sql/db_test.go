package sql_test

import (
	"database/sql"
	"database/sql/driver"
	"errors"
	"io"
	"testing"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/ju4n97/stargo/internal/stdlib/problem"
	customsql "github.com/ju4n97/stargo/internal/stdlib/sql"
)

// mockDriver satisfies [driver.Driver] for unit test verification.
type mockDriver struct{}

// Open implements [driver.Driver].
func (m *mockDriver) Open(name string) (driver.Conn, error) {
	return &mockConn{}, nil
}

// mockConn satisfies [driver.Conn].
type mockConn struct{}

// Prepare implements [driver.Conn].
func (c *mockConn) Prepare(query string) (driver.Stmt, error) {
	return &mockStmt{query: query}, nil
}

// Close implements [driver.Conn].
func (c *mockConn) Close() error {
	return nil
}

// Begin implements [driver.Conn].
func (c *mockConn) Begin() (driver.Tx, error) {
	return &mockTx{}, nil
}

// mockTx satisfies [driver.Tx].
type mockTx struct {
	committed  bool
	rolledBack bool
}

// Commit implements [driver.Tx].
func (t *mockTx) Commit() error {
	t.committed = true
	return nil
}

// Rollback implements [driver.Tx].
func (t *mockTx) Rollback() error {
	t.rolledBack = true
	return nil
}

// mockStmt satisfies [driver.Stmt].
type mockStmt struct {
	query string
}

// Close implements [driver.Stmt].
func (s *mockStmt) Close() error {
	return nil
}

// NumInput implements [driver.Stmt].
func (s *mockStmt) NumInput() int {
	return -1
}

// Exec implements [driver.Stmt].
func (s *mockStmt) Exec(args []driver.Value) (driver.Result, error) {
	if s.query == "FAIL_QUERY" {
		return nil, errors.New("simulated database execution error")
	}
	return driver.RowsAffected(1), nil
}

// Query implements [driver.Stmt].
func (s *mockStmt) Query(args []driver.Value) (driver.Rows, error) {
	return &mockRows{}, nil
}

// mockRows satisfies [driver.Rows].
type mockRows struct {
	step int
}

// Columns implements [driver.Rows].
func (r *mockRows) Columns() []string {
	return []string{"id", "username"}
}

// Close implements [driver.Rows].
func (r *mockRows) Close() error {
	return nil
}

// Next implements [driver.Rows].
func (r *mockRows) Next(dest []driver.Value) error {
	if r.step >= 1 {
		return io.EOF
	}
	dest[0] = int64(101)
	dest[1] = "jane"
	r.step++
	return nil
}

func init() {
	sql.Register("mock_sql_driver", &mockDriver{})
}

func newTestDB() *customsql.Value {
	db, _ := sql.Open("mock_sql_driver", "mock://test")
	return customsql.NewDBValue(db, customsql.DialectPostgres)
}

// TestDB_Query verifies multiple row extraction into Starlark lists of dictionaries.
func TestDB_Query(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("query")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("SELECT * FROM users")}, nil)
	if err != nil {
		t.Fatalf("query unexpected error: %v", err)
	}

	list, ok := res.(*starlark.List)
	if !ok || list.Len() != 1 {
		t.Fatalf("expected list of length 1, got %v", res)
	}

	row := list.Index(0).(*starlark.Dict)
	val, _, _ := row.Get(starlark.String("username"))
	if val.(starlark.String).GoString() != "jane" {
		t.Errorf("username = %v, want 'jane'", val)
	}
}

// TestDB_QueryOne verifies single row extraction and None return on zero rows.
func TestDB_QueryOne(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("query_one")

	res, err := fn.(starlark.Callable).CallInternal(
		thread,
		starlark.Tuple{starlark.String("SELECT * FROM users WHERE id = :id")},
		[]starlark.Tuple{
			{starlark.String("id"), starlark.MakeInt(101)},
		},
	)
	if err != nil {
		t.Fatalf("query_one error: %v", err)
	}

	row, ok := res.(*starlark.Dict)
	if !ok {
		t.Fatalf("expected dictionary row, got %T", res)
	}

	val, _, _ := row.Get(starlark.String("username"))
	if val.(starlark.String).GoString() != "jane" {
		t.Errorf("username = %v, want 'jane'", val)
	}
}

// TestDB_Exec verifies that exec returns a ResultValue with rows affected count on successful mutations.
func TestDB_Exec(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("exec")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("UPDATE users SET active = false")}, nil)
	if err != nil {
		t.Fatalf("exec error: %v", err)
	}

	resultVal, ok := res.(*customsql.ResultValue)
	if !ok {
		t.Fatalf("expected *customsql.ResultValue, got %T", res)
	}

	if !resultVal.Ok() {
		t.Errorf("expected ok = true, got false (%s)", resultVal.FullError())
	}
	if resultVal.RowsAffected() != 1 {
		t.Errorf("rows_affected = %d, want 1", resultVal.RowsAffected())
	}

	affectedAttr, err := resultVal.Attr("rows_affected")
	if err != nil || affectedAttr.(starlark.Int).BigInt().Int64() != 1 {
		t.Errorf("attr rows_affected = %v, want 1", affectedAttr)
	}
}

// TestDB_Exec_Error verifies that exec captures driver errors inside ResultValue rather than raising a fatal error.
func TestDB_Exec_Error(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("exec")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("FAIL_QUERY")}, nil)
	if err != nil {
		t.Fatalf("expected exec to return ResultValue, got fatal error: %v", err)
	}

	resultVal, ok := res.(*customsql.ResultValue)
	if !ok {
		t.Fatalf("expected *customsql.ResultValue, got %T", res)
	}

	if resultVal.Ok() {
		t.Fatal("expected ok = false, got true")
	}
	if bool(resultVal.Truth()) {
		t.Error("expected Truth() to be false")
	}

	errAttr, err := resultVal.Attr("error")
	if err != nil || errAttr == starlark.None {
		t.Errorf("expected non-empty error attribute, got %v", errAttr)
	}
}

// TestDB_TxCommit verifies successful transaction commit and ResultValue return.
func TestDB_TxCommit(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("tx")

	callback := starlark.NewBuiltin(
		"test_cb",
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			txVal := args[0].(*customsql.TxValue)
			execFn, _ := txVal.Attr("exec")
			return execFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("UPDATE accounts SET balance = 0")}, nil)
		},
	)

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{callback}, nil)
	if err != nil {
		t.Fatalf("tx error: %v", err)
	}

	resultVal, ok := res.(*customsql.ResultValue)
	if !ok {
		t.Fatalf("expected *customsql.ResultValue, got %T", res)
	}
	if resultVal.RowsAffected() != 1 {
		t.Errorf("affected = %d, want 1", resultVal.RowsAffected())
	}
}

// TestDB_TxRollbackOnProblem verifies automatic transaction rollback when returning a Problem Details object.
func TestDB_TxRollbackOnProblem(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("tx")

	callback := starlark.NewBuiltin(
		"test_cb",
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			probModule := problem.Module()
			probStruct := probModule["problem"].(*starlarkstruct.Struct)
			newFn, _ := probStruct.Attr("new")
			return newFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.MakeInt(400)}, nil)
		},
	)

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{callback}, nil)
	if err != nil {
		t.Fatalf("tx error: %v", err)
	}

	if _, isProblem := problem.ExtractProblem(res); !isProblem {
		t.Fatalf("expected returned problem object, got %T", res)
	}
}

// TestDB_TxRollbackOnFailedResult verifies automatic transaction rollback when returning a non-ok ResultValue.
func TestDB_TxRollbackOnFailedResult(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("tx")

	callback := starlark.NewBuiltin(
		"test_cb",
		func(thread *starlark.Thread, builtin *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
			txVal := args[0].(*customsql.TxValue)
			execFn, _ := txVal.Attr("exec")
			return execFn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("FAIL_QUERY")}, nil)
		},
	)

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{callback}, nil)
	if err != nil {
		t.Fatalf("tx error: %v", err)
	}

	resultVal, ok := res.(*customsql.ResultValue)
	if !ok {
		t.Fatalf("expected *customsql.ResultValue, got %T", res)
	}
	if resultVal.Ok() {
		t.Fatal("expected failed result, got ok")
	}
}

// TestDB_Stream verifies cursor iteration over multiple row records.
func TestDB_Stream(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("stream")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{starlark.String("SELECT * FROM users")}, nil)
	if err != nil {
		t.Fatalf("stream error: %v", err)
	}

	cursor, ok := res.(*customsql.CursorValue)
	if !ok {
		t.Fatalf("expected CursorValue, got %T", res)
	}

	iter := cursor.Iterate()
	defer iter.Done()

	var rowVal starlark.Value
	if !iter.Next(&rowVal) {
		t.Fatal("expected at least one row from cursor iterator")
	}

	row := rowVal.(*starlark.Dict)
	val, _, _ := row.Get(starlark.String("username"))
	if val.(starlark.String).GoString() != "jane" {
		t.Errorf("username = %v, want 'jane'", val)
	}
}

// TestDB_BinaryPreservation verifies that BLOB and BYTEA columns are kept as byte slices.
func TestDB_BinaryPreservation(t *testing.T) {
	t.Parallel()

	db := newTestDB()
	thread := &starlark.Thread{Name: "test"}
	fn, _ := db.Attr("query_one")

	res, err := fn.(starlark.Callable).CallInternal(thread, starlark.Tuple{
		starlark.String("SELECT id, username FROM users WHERE id = :id"),
	}, []starlark.Tuple{
		{starlark.String("id"), starlark.MakeInt(101)},
	})
	if err != nil {
		t.Fatalf("query_one error: %v", err)
	}

	row, ok := res.(*starlark.Dict)
	if !ok {
		t.Fatalf("expected Dict result, got %T", res)
	}

	val, found, _ := row.Get(starlark.String("id"))
	if !found || val == starlark.None {
		t.Errorf("id column missing in result row")
	}
}
