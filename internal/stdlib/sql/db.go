package sql

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql" // MySQL driver
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"      // PostgreSQL driver
	mssql "github.com/microsoft/go-mssqldb" // MSSQL driver
	"go.starlark.net/starlark"
	"modernc.org/sqlite" // SQLite driver

	"github.com/ju4n97/stargo/internal/runtime"
	"github.com/ju4n97/stargo/internal/stdlib/problem"
)

// sqlExecutor unifies *sql.DB and *sql.Tx under a shared execution interface.
type sqlExecutor interface {
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// ResultValue represents the outcome of an executed modifying SQL statement.
// It exposes structured execution metadata matching http.ResponseValue conventions.
type ResultValue struct {
	rowsAffected int64
	ok           bool
	errCode      string
	errMessage   string
	fullError    string
}

// String implements [starlark.Value].
func (rv *ResultValue) String() string {
	if rv.ok {
		return fmt.Sprintf("<Result rows_affected=%d>", rv.rowsAffected)
	}
	if rv.errCode != "" {
		return fmt.Sprintf("<Result error=%q code=%q>", rv.fullError, rv.errCode)
	}
	return fmt.Sprintf("<Result error=%q>", rv.fullError)
}

// Type implements [starlark.Value].
func (rv *ResultValue) Type() string {
	return "Result"
}

// Freeze implements [starlark.Value].
func (rv *ResultValue) Freeze() {
}

// Truth implements [starlark.Value]. Returns True if the statement succeeded without error.
func (rv *ResultValue) Truth() starlark.Bool {
	return starlark.Bool(rv.ok)
}

// Hash implements [starlark.Value].
func (rv *ResultValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Result")
}

// RowsAffected returns the number of database rows affected by the statement.
func (rv *ResultValue) RowsAffected() int64 {
	return rv.rowsAffected
}

// Ok reports whether the statement executed successfully without driver errors.
func (rv *ResultValue) Ok() bool {
	return rv.ok
}

// ErrCode returns the database engine-specific error code string, if any.
func (rv *ResultValue) ErrCode() string {
	return rv.errCode
}

// FullError returns the complete diagnostic error description.
func (rv *ResultValue) FullError() string {
	return rv.fullError
}

// ErrMessage returns the underlying driver error message string.
func (rv *ResultValue) ErrMessage() string {
	return rv.errMessage
}

// Attr resolves property attribute names on ResultValue.
func (rv *ResultValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "rows_affected", "affected":
		return starlark.MakeInt64(rv.rowsAffected), nil
	case "ok":
		return starlark.Bool(rv.ok), nil
	case "error":
		if rv.ok {
			return starlark.None, nil
		}
		return starlark.String(rv.fullError), nil
	case "code":
		if rv.errCode == "" {
			return starlark.None, nil
		}
		return starlark.String(rv.errCode), nil
	case "message":
		if rv.ok {
			return starlark.None, nil
		}
		return starlark.String(rv.errMessage), nil
	default:
		return nil, nil
	}
}

// AttrNames returns all supported attribute names on ResultValue.
func (rv *ResultValue) AttrNames() []string {
	return []string{"rows_affected", "affected", "ok", "error", "code", "message"}
}

// Value wraps a database connection pool as an attribute-accessible Starlark value.
type Value struct {
	db      *sql.DB
	dialect Dialect
}

// NewDBValue constructs a DBValue wrapping an existing sql.DB pool and dialect.
func NewDBValue(db *sql.DB, dialect Dialect) *Value {
	return &Value{db: db, dialect: dialect}
}

// String implements [starlark.Value].
func (dv *Value) String() string {
	return fmt.Sprintf("<DB %s>", dv.dialect)
}

// Type implements [starlark.Value].
func (dv *Value) Type() string {
	return "DB"
}

// Freeze implements [starlark.Value].
func (dv *Value) Freeze() {
}

// Truth implements [starlark.Value].
func (dv *Value) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (dv *Value) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: DB")
}

// DB returns the underlying standard sql.DB connection pool.
func (dv *Value) DB() *sql.DB {
	return dv.db
}

// Attr resolves method names on DBValue.
func (dv *Value) Attr(name string) (starlark.Value, error) {
	switch name {
	case "query":
		return starlark.NewBuiltin("DB.query", dv.builtinQuery), nil
	case "query_one":
		return starlark.NewBuiltin("DB.query_one", dv.builtinQueryOne), nil
	case "exec":
		return starlark.NewBuiltin("DB.exec", dv.builtinExec), nil
	case "stream":
		return starlark.NewBuiltin("DB.stream", dv.builtinStream), nil
	case "tx":
		return starlark.NewBuiltin("DB.tx", dv.builtinTx), nil
	case "close":
		return starlark.NewBuiltin("DB.close", dv.builtinClose), nil
	default:
		return nil, nil
	}
}

// AttrNames returns all supported method attribute names on DBValue.
func (dv *Value) AttrNames() []string {
	return []string{"query", "query_one", "exec", "stream", "tx", "close"}
}

// builtinQuery executes a query returning a list of row dictionaries.
func (dv *Value) builtinQuery(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execQuery(getContext(thread), dv.db, dv.dialect, b.Name(), args, kwargs)
}

// builtinQueryOne executes a query expecting zero or one row.
func (dv *Value) builtinQueryOne(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execQueryOne(getContext(thread), dv.db, dv.dialect, b.Name(), args, kwargs)
}

// builtinExec executes an INSERT, UPDATE, DELETE, or procedure statement and returns a ResultValue.
func (dv *Value) builtinExec(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execExec(getContext(thread), dv.db, dv.dialect, b.Name(), args, kwargs)
}

// builtinStream returns an active cursor iterator for chunked streaming without buffering.
func (dv *Value) builtinStream(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	ctx := getContext(thread)
	query, params, err := parseQueryParams(b.Name(), args, kwargs)
	if err != nil {
		return nil, err
	}

	compiled, sqlArgs, err := Compile(dv.dialect, query, params)
	if err != nil {
		return nil, err
	}

	rows, err := dv.db.QueryContext(ctx, compiled, sqlArgs...)
	if err != nil {
		return nil, wrapDriverError(b.Name(), err)
	}

	cols, err := rows.Columns()
	if err != nil {
		rows.Close()
		return nil, err
	}
	colTypes, _ := rows.ColumnTypes()

	return &CursorValue{rows: rows, cols: cols, colTypes: colTypes}, nil
}

// builtinTx executes a callback inside an atomic transaction, rolling back on error, problem details, or failed Result.
func (dv *Value) builtinTx(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var callback starlark.Callable
	if err := starlark.UnpackArgs(b.Name(), args, kwargs, "fn", &callback); err != nil {
		return nil, err
	}

	ctx := getContext(thread)
	tx, err := dv.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("%s: begin transaction: %w", b.Name(), err)
	}
	defer tx.Rollback()

	txVal := &TxValue{tx: tx, dialect: dv.dialect}
	result, err := starlark.Call(thread, callback, starlark.Tuple{txVal}, nil)
	if err != nil {
		return nil, err
	}

	// Automatic rollback when callback returns an RFC 9457 Problem Details object
	if _, isProblem := problem.ExtractProblem(result); isProblem {
		return result, nil
	}

	// Automatic rollback when callback returns a failed Result
	if resVal, isResult := result.(*ResultValue); isResult && !resVal.ok {
		return result, nil
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: commit transaction: %w", b.Name(), err)
	}

	return result, nil
}

// builtinClose releases all connections in the database pool.
func (dv *Value) builtinClose(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	if err := starlark.UnpackArgs(b.Name(), args, kwargs); err != nil {
		return nil, err
	}
	return starlark.None, dv.db.Close()
}

// TxValue represents an in-progress atomic database transaction.
type TxValue struct {
	tx      *sql.Tx
	dialect Dialect
}

// String implements [starlark.Value].
func (tv *TxValue) String() string {
	return fmt.Sprintf("<Tx %s>", tv.dialect)
}

// Type implements [starlark.Value].
func (tv *TxValue) Type() string {
	return "Tx"
}

// Freeze implements [starlark.Value].
func (tv *TxValue) Freeze() {
}

// Truth implements [starlark.Value].
func (tv *TxValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (tv *TxValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Tx")
}

// Attr implements [starlark.Value].
func (tv *TxValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "query":
		return starlark.NewBuiltin("Tx.query", tv.builtinQuery), nil
	case "query_one":
		return starlark.NewBuiltin("Tx.query_one", tv.builtinQueryOne), nil
	case "exec":
		return starlark.NewBuiltin("Tx.exec", tv.builtinExec), nil
	default:
		return nil, nil
	}
}

// AttrNames returns all supported method attribute names on TxValue.
func (tv *TxValue) AttrNames() []string {
	return []string{"query", "query_one", "exec"}
}

// builtinQuery executes a query inside this transaction.
func (tv *TxValue) builtinQuery(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execQuery(getContext(thread), tv.tx, tv.dialect, b.Name(), args, kwargs)
}

// builtinQueryOne executes a query expecting zero or one row inside this transaction.
func (tv *TxValue) builtinQueryOne(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execQueryOne(getContext(thread), tv.tx, tv.dialect, b.Name(), args, kwargs)
}

// builtinExec executes a modifying SQL statement inside this transaction and returns a ResultValue.
func (tv *TxValue) builtinExec(
	thread *starlark.Thread,
	b *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return execExec(getContext(thread), tv.tx, tv.dialect, b.Name(), args, kwargs)
}

// execQuery handles query compilation and row scanning for any sqlExecutor.
func execQuery(
	ctx context.Context,
	exec sqlExecutor,
	dialect Dialect,
	name string,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	query, params, err := parseQueryParams(name, args, kwargs)
	if err != nil {
		return nil, err
	}

	compiled, sqlArgs, err := Compile(dialect, query, params)
	if err != nil {
		return nil, err
	}

	rows, err := exec.QueryContext(ctx, compiled, sqlArgs...)
	if err != nil {
		return nil, wrapDriverError(name, err)
	}
	defer rows.Close()

	return scanAllRows(rows)
}

// execQueryOne handles single-row query compilation and extraction.
func execQueryOne(
	ctx context.Context,
	exec sqlExecutor,
	dialect Dialect,
	name string,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	query, params, err := parseQueryParams(name, args, kwargs)
	if err != nil {
		return nil, err
	}

	compiled, sqlArgs, err := Compile(dialect, query, params)
	if err != nil {
		return nil, err
	}

	rows, err := exec.QueryContext(ctx, compiled, sqlArgs...)
	if err != nil {
		return nil, wrapDriverError(name, err)
	}
	defer rows.Close()

	return scanSingleRow(rows)
}

// execExec compiles and runs mutation queries, returning an inspectable ResultValue.
func execExec(
	ctx context.Context,
	exec sqlExecutor,
	dialect Dialect,
	name string,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	query, params, err := parseQueryParams(name, args, kwargs)
	if err != nil {
		return nil, err
	}

	compiled, sqlArgs, err := Compile(dialect, query, params)
	if err != nil {
		return nil, err
	}

	res, err := exec.ExecContext(ctx, compiled, sqlArgs...)
	if err != nil {
		code, msg, fullErr := extractDriverError(name, err)
		return &ResultValue{
			rowsAffected: 0,
			ok:           false,
			errCode:      code,
			errMessage:   msg,
			fullError:    fullErr,
		}, nil
	}

	affected, err := res.RowsAffected()
	if err != nil {
		code, msg, fullErr := extractDriverError(name, err)
		return &ResultValue{
			rowsAffected: 0,
			ok:           false,
			errCode:      code,
			errMessage:   msg,
			fullError:    fullErr,
		}, nil
	}

	return &ResultValue{
		rowsAffected: affected,
		ok:           true,
	}, nil
}

// CursorValue wraps active database rows for streamable iteration.
type CursorValue struct {
	rows     *sql.Rows
	cols     []string
	colTypes []*sql.ColumnType
}

// String implements [starlark.Value].
func (cv *CursorValue) String() string {
	return "<cursor>"
}

// Type implements [starlark.Value].
func (cv *CursorValue) Type() string {
	return "Cursor"
}

// Freeze implements [starlark.Value].
func (cv *CursorValue) Freeze() {
}

// Truth implements [starlark.Value].
func (cv *CursorValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (cv *CursorValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Cursor")
}

// Iterate implements [starlark.Value].
func (cv *CursorValue) Iterate() starlark.Iterator {
	return &cursorIterator{cursor: cv}
}

// cursorIterator tracks streaming iteration state over an open sql.Rows cursor.
type cursorIterator struct {
	cursor *CursorValue
}

// Next advances the cursor and parses the next row into a Starlark value.
func (ci *cursorIterator) Next(p *starlark.Value) bool {
	if !ci.cursor.rows.Next() {
		ci.cursor.rows.Close()
		return false
	}

	rowMap, err := scanRowMap(ci.cursor.rows, ci.cursor.cols, ci.cursor.colTypes)
	if err != nil {
		ci.cursor.rows.Close()
		return false
	}

	starVal, err := runtime.ToStarlarkValue(rowMap)
	if err != nil {
		ci.cursor.rows.Close()
		return false
	}

	*p = starVal
	return true
}

// Done closes the underlying rows when iteration stops.
func (ci *cursorIterator) Done() {
	ci.cursor.rows.Close()
}

// getContext extracts the request context attached to the thread or falls back to Background.
func getContext(thread *starlark.Thread) context.Context {
	if ctx, ok := runtime.ContextFromThread(thread); ok && ctx != nil {
		return ctx
	}
	return context.Background()
}

// parseQueryParams unpacks positional SQL string and keyword parameters into a parameter map.
func parseQueryParams(name string, args starlark.Tuple, kwargs []starlark.Tuple) (string, map[string]any, error) {
	var query string
	if err := starlark.UnpackPositionalArgs(name, args, nil, 1, &query); err != nil {
		return "", nil, err
	}

	params := make(map[string]any, len(kwargs))
	for _, kw := range kwargs {
		key := kw.Index(0).(starlark.String).GoString()
		goVal, err := runtime.ToGoValue(kw.Index(1))
		if err != nil {
			return "", nil, fmt.Errorf("%s: parameter :%s: %w", name, key, err)
		}
		params[key] = goVal
	}

	return query, params, nil
}

// scanAllRows reads all rows into a Starlark list of dictionaries.
func scanAllRows(rows *sql.Rows) (starlark.Value, error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	colTypes, _ := rows.ColumnTypes()

	var results []starlark.Value
	for rows.Next() {
		rowMap, err := scanRowMap(rows, cols, colTypes)
		if err != nil {
			return nil, err
		}
		starVal, err := runtime.ToStarlarkValue(rowMap)
		if err != nil {
			return nil, err
		}
		results = append(results, starVal)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if results == nil {
		results = []starlark.Value{}
	}

	return starlark.NewList(results), nil
}

// scanSingleRow reads a single row into a dictionary or returns None if empty.
func scanSingleRow(rows *sql.Rows) (starlark.Value, error) {
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return starlark.None, nil
	}

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	colTypes, _ := rows.ColumnTypes()

	rowMap, err := scanRowMap(rows, cols, colTypes)
	if err != nil {
		return nil, err
	}

	return runtime.ToStarlarkValue(rowMap)
}

// scanRowMap reads column values from the active row, keeping binary payloads intact.
func scanRowMap(rows *sql.Rows, cols []string, colTypes []*sql.ColumnType) (map[string]any, error) {
	values := make([]any, len(cols))
	ptrs := make([]any, len(cols))
	for i := range values {
		ptrs[i] = &values[i]
	}

	if err := rows.Scan(ptrs...); err != nil {
		return nil, err
	}

	row := make(map[string]any, len(cols))
	for i, col := range cols {
		val := values[i]
		switch v := val.(type) {
		case []byte:
			isBinary := false
			if i < len(colTypes) && colTypes[i] != nil {
				isBinary = isBinaryType(colTypes[i].DatabaseTypeName())
			}
			if isBinary {
				val = bytes.Clone(v)
			} else {
				val = string(v)
			}
		case time.Time:
			val = v.Format(time.RFC3339)
		}
		row[col] = val
	}

	return row, nil
}

// isBinaryType reports whether the database column type stores raw binary bytes.
func isBinaryType(typeName string) bool {
	upper := strings.ToUpper(typeName)
	return upper == "BYTEA" || upper == "IMAGE" || strings.Contains(upper, "BLOB") || strings.Contains(upper, "BINARY")
}

// extractDriverError extracts engine-specific error codes, messages, and canonical formats.
func extractDriverError(name string, err error) (code, message, fullError string) {
	if pgErr, ok := errors.AsType[*pgconn.PgError](err); ok {
		code = pgErr.Code
		message = pgErr.Message
		fullError = fmt.Sprintf("%s: postgres [%s]: %s (constraint: %s)", name, pgErr.Code, pgErr.Message, pgErr.ConstraintName)
		return code, message, fullError
	}

	if msErr, ok := errors.AsType[mssql.Error](err); ok {
		code = strconv.Itoa(int(msErr.Number))
		message = msErr.Message
		fullError = fmt.Sprintf("%s: sqlserver [%d]: %s", name, msErr.Number, msErr.Message)
		return code, message, fullError
	}

	if myErr, ok := errors.AsType[*mysql.MySQLError](err); ok {
		code = strconv.Itoa(int(myErr.Number))
		message = myErr.Message
		fullError = fmt.Sprintf("%s: mysql [%d]: %s", name, myErr.Number, myErr.Message)
		return code, message, fullError
	}

	if sqErr, ok := errors.AsType[*sqlite.Error](err); ok {
		code = strconv.Itoa(sqErr.Code())
		message = sqErr.Error()
		fullError = fmt.Sprintf("%s: sqlite [%d]: %s", name, sqErr.Code(), sqErr.Error())
		return code, message, fullError
	}

	message = err.Error()
	fullError = fmt.Sprintf("%s: %s", name, err.Error())
	return code, message, fullError
}

// wrapDriverError unwraps driver-specific error codes into structured error messages.
func wrapDriverError(name string, err error) error {
	_, _, fullErr := extractDriverError(name, err)
	return errors.New(fullErr)
}
