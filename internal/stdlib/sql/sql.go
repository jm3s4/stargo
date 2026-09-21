package sql

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"time"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"
)

// Module exports the strict Starlark environment for @std//sql.star.
func Module() starlark.StringDict {
	members := starlark.StringDict{
		"connect":   starlark.NewBuiltin("sql.connect", builtinConnect),
		"postgres":  starlark.NewBuiltin("sql.postgres", builtinPostgres),
		"sqlserver": starlark.NewBuiltin("sql.sqlserver", builtinSQLServer),
		"sqlite":    starlark.NewBuiltin("sql.sqlite", builtinSQLite),
		"mysql":     starlark.NewBuiltin("sql.mysql", builtinMySQL),
	}

	return starlark.StringDict{
		"sql": starlarkstruct.FromStringDict(starlark.String("sql"), members),
	}
}

// builtinConnect opens a connection pool using a dynamic driver name ("postgres", "sqlserver", etc.).
func builtinConnect(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	var driverName, connURL string
	maxOpen := 25
	maxIdle := 5
	idleTimeoutStr := "5m"
	maxLifetimeStr := ""

	if err := starlark.UnpackArgs(builtin.Name(), args, kwargs,
		"driver", &driverName,
		"url", &connURL,
		"max_open?", &maxOpen,
		"max_idle?", &maxIdle,
		"idle_timeout?", &idleTimeoutStr,
		"max_lifetime?", &maxLifetimeStr,
	); err != nil {
		return nil, err
	}

	dialect, candidates, err := resolveDialectCandidates(driverName)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", builtin.Name(), err)
	}

	return openPool(builtin.Name(), dialect, candidates, connURL, maxOpen, maxIdle, idleTimeoutStr, maxLifetimeStr)
}

// builtinPostgres creates a PostgreSQL connection pool using pgx or lib/pq.
func builtinPostgres(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return parseAndOpen(builtin.Name(), DialectPostgres, []string{"pgx", "postgres"}, args, kwargs)
}

// builtinSQLServer creates a Microsoft SQL Server connection pool using go-mssqldb.
func builtinSQLServer(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return parseAndOpen(builtin.Name(), DialectSQLServer, []string{"sqlserver", "mssql"}, args, kwargs)
}

// builtinSQLite creates an embedded SQLite database connection pool.
func builtinSQLite(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return parseAndOpen(builtin.Name(), DialectSQLite, []string{"sqlite", "sqlite3"}, args, kwargs)
}

// builtinMySQL creates a MySQL database connection pool.
func builtinMySQL(
	thread *starlark.Thread,
	builtin *starlark.Builtin,
	args starlark.Tuple,
	kwargs []starlark.Tuple,
) (starlark.Value, error) {
	return parseAndOpen(builtin.Name(), DialectMySQL, []string{"mysql"}, args, kwargs)
}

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

func resolveDialectCandidates(driverName string) (Dialect, []string, error) {
	switch strings.ToLower(driverName) {
	case "postgres", "postgresql", "pgx":
		return DialectPostgres, []string{"pgx", "postgres"}, nil
	case "sqlserver", "mssql":
		return DialectSQLServer, []string{"sqlserver", "mssql"}, nil
	case "sqlite", "sqlite3":
		return DialectSQLite, []string{"sqlite", "sqlite3"}, nil
	case "mysql":
		return DialectMySQL, []string{"mysql"}, nil
	default:
		return 0, nil, fmt.Errorf("unsupported database driver %q (supported: postgres, sqlserver, sqlite, mysql)", driverName)
	}
}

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
