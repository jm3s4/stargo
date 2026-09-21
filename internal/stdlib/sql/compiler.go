package sql

import (
	"fmt"
	"regexp"
	"strings"
)

// Dialect identifies the database engine and dictates the parameter binding syntax.
type Dialect int

// Supported SQL dialects.
const (
	DialectPostgres Dialect = iota
	DialectMySQL
	DialectSQLite
	DialectSQLServer
)

// String returns the canonical human-readable name of the database dialect.
func (d Dialect) String() string {
	switch d {
	case DialectPostgres:
		return "postgres"
	case DialectMySQL:
		return "mysql"
	case DialectSQLite:
		return "sqlite"
	case DialectSQLServer:
		return "sqlserver"
	default:
		return "unknown"
	}
}

// sqlTokenRegex isolates SQL string literals, double-quoted identifiers, comments,
// PostgreSQL type casts, and :name parameter tokens in a single scanner pass.
var sqlTokenRegex = regexp.MustCompile(
	`(?s)('(\\.|''|[^'\\])*'|"(\\.|""|[^"\\])*"|--[^\r\n]*|/\*.*?\*/|::[a-zA-Z0-9_]+|:([a-zA-Z_][a-zA-Z0-9_]*))`,
)

// Compile transforms queries containing :named placeholders into native wire placeholders.
func Compile(dialect Dialect, query string, params map[string]any) (string, []any, error) {
	var args []any
	paramPositions := make(map[string]int)
	var compileErr error

	compiled := sqlTokenRegex.ReplaceAllStringFunc(query, func(token string) string {
		if compileErr != nil {
			return token
		}

		// Preserve single/double quoted literals, comments, and PostgreSQL ::cast operators untouched
		if strings.HasPrefix(token, "'") || strings.HasPrefix(token, "\"") || strings.HasPrefix(token, "--") ||
			strings.HasPrefix(token, "/*") ||
			strings.HasPrefix(token, "::") {
			return token
		}

		paramName := token[1:]
		val, exists := params[paramName]
		if !exists {
			compileErr = fmt.Errorf("missing query parameter :%s", paramName)
			return token
		}

		switch dialect {
		case DialectPostgres:
			pos, seen := paramPositions[paramName]
			if !seen {
				args = append(args, val)
				pos = len(args)
				paramPositions[paramName] = pos
			}
			return fmt.Sprintf("$%d", pos)

		case DialectSQLServer:
			pos, seen := paramPositions[paramName]
			if !seen {
				args = append(args, val)
				pos = len(args)
				paramPositions[paramName] = pos
			}
			return fmt.Sprintf("@p%d", pos)

		case DialectMySQL, DialectSQLite:
			args = append(args, val)
			return "?"

		default:
			return token
		}
	})

	if compileErr != nil {
		return "", nil, compileErr
	}

	return compiled, args, nil
}
