package sql

import (
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// DialectValue represents a database engine constructor that can either be invoked
// directly as a callable or accessed via its .connect method attribute.
type DialectValue struct {
	name       string
	dialect    Dialect
	candidates []string
}

// newDialectValue constructs a DialectValue for a given engine and candidate driver names.
func newDialectValue(name string, dialect Dialect, candidates []string) *DialectValue {
	return &DialectValue{
		name:       name,
		dialect:    dialect,
		candidates: candidates,
	}
}

// String implements [starlark.Value].
func (dv *DialectValue) String() string {
	return fmt.Sprintf("<dialect %s>", dv.name)
}

// Type implements [starlark.Value].
func (dv *DialectValue) Type() string {
	return "Dialect"
}

// Freeze implements [starlark.Value].
func (dv *DialectValue) Freeze() {
}

// Truth implements [starlark.Value].
func (dv *DialectValue) Truth() starlark.Bool {
	return starlark.True
}

// Hash implements [starlark.Value].
func (dv *DialectValue) Hash() (uint32, error) {
	return 0, errors.New("unhashable type: Dialect")
}

// Name implements [starlark.Callable].
func (dv *DialectValue) Name() string {
	return dv.name
}

// CallInternal implements [starlark.Callable] allowing direct invocation like sqlite(url = "...").
func (dv *DialectValue) CallInternal(
	thread *starlark.Thread,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return parseAndOpen(dv.name, dv.dialect, dv.candidates, args, kwargs)
}

// Attr resolves method names on DialectValue, supporting dialect.connect(...).
func (dv *DialectValue) Attr(name string) (starlark.Value, error) {
	switch name {
	case "connect":
		return starlark.NewBuiltin(dv.name+".connect", func(
			thread *starlark.Thread,
			b *starlark.Builtin,
			args starlark.Tuple,
			kwargs []starlark.Tuple,
		) (starlark.Value, error) {
			return parseAndOpen(b.Name(), dv.dialect, dv.candidates, args, kwargs)
		}), nil
	default:
		return nil, nil
	}
}

// AttrNames returns all supported attribute names on DialectValue.
func (dv *DialectValue) AttrNames() []string {
	return []string{"connect"}
}

// Module exports the strict Starlark environment for @std//sql.star.
func Module() starlark.StringDict {
	postgresVal := newDialectValue("postgres", DialectPostgres, []string{"pgx", "postgres"})
	sqlserverVal := newDialectValue("sqlserver", DialectSQLServer, []string{"sqlserver", "mssql"})
	sqliteVal := newDialectValue("sqlite", DialectSQLite, []string{"sqlite", "sqlite3"})
	mysqlVal := newDialectValue("mysql", DialectMySQL, []string{"mysql"})

	members := starlark.StringDict{
		"postgres":  postgresVal,
		"sqlserver": sqlserverVal,
		"sqlite":    sqliteVal,
		"mysql":     mysqlVal,
	}

	sqlStruct := starlarkstruct.FromStringDict(starlark.String("sql"), members)

	return starlark.StringDict{
		"sql":       sqlStruct,
		"postgres":  postgresVal,
		"sqlserver": sqlserverVal,
		"sqlite":    sqliteVal,
		"mysql":     mysqlVal,
	}
}

// parseAndOpen unpacks pool options and opens a connection pool for a specific dialect.
func parseAndOpen(
	funcName string,
	dialect Dialect,
	candidates []string,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var connURL string
	maxOpen := 25
	maxIdle := 5
	idleTimeoutStr := "5m"
	maxLifetimeStr := ""

	if err := starlark.UnpackArgs(funcName, args, kwargs,
		"url", &connURL,
		"max_open?", &maxOpen,
		"max_idle?", &maxIdle,
		"idle_timeout?", &idleTimeoutStr,
		"max_lifetime?", &maxLifetimeStr,
	); err != nil {
		return nil, err
	}

	return openPool(funcName, dialect, candidates, connURL, maxOpen, maxIdle, idleTimeoutStr, maxLifetimeStr)
}

// openPool configures socket limits, idle timeouts, and instantiates the Value wrapper.
func openPool(
	funcName string,
	dialect Dialect,
	candidates []string,
	connURL string,
	maxOpen, maxIdle int,
	idleTimeoutStr, maxLifetimeStr string,
) (starlark.Value, error) {
	driverName := resolveDriverName(candidates)
	if driverName == "" {
		return nil, fmt.Errorf("%s: no supported driver registered in binary (checked: %v)", funcName, candidates)
	}

	db, err := sql.Open(driverName, connURL)
	if err != nil {
		return nil, fmt.Errorf("%s: connect: %w", funcName, err)
	}

	db.SetMaxOpenConns(maxOpen)
	db.SetMaxIdleConns(maxIdle)

	if idleTimeoutStr != "" {
		d, err := time.ParseDuration(idleTimeoutStr)
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: invalid idle_timeout %q: %w", funcName, idleTimeoutStr, err)
		}
		db.SetConnMaxIdleTime(d)
	}

	if maxLifetimeStr != "" {
		d, err := time.ParseDuration(maxLifetimeStr)
		if err != nil {
			db.Close()
			return nil, fmt.Errorf("%s: invalid max_lifetime %q: %w", funcName, maxLifetimeStr, err)
		}
		db.SetConnMaxLifetime(d)
	}

	return &Value{db: db, dialect: dialect}, nil
}

// resolveDriverName returns the first driver candidate registered in Go's sql registry.
func resolveDriverName(candidates []string) string {
	available := sql.Drivers()
	for _, c := range candidates {
		if slices.Contains(available, c) {
			return c
		}
	}
	if len(candidates) > 0 {
		return candidates[0]
	}
	return ""
}
