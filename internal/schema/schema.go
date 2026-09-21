// Package schema defines the runtime data contract, validation engine,
// scalar coercion, and egress masking for StarAPI.
package schema

import (
	"net"
	"net/mail"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// Kind identifies the structural or scalar category of a schema definition.
type Kind int

// Supported schema kinds.
const (
	KindInvalid Kind = iota
	KindString
	KindInt
	KindFloat
	KindBool
	KindAny
	KindObject
	KindList
	KindRecord
	KindUnion
	KindFile
)

// String returns the canonical name of the schema kind.
func (k Kind) String() string {
	switch k {
	case KindString:
		return "string"
	case KindInt:
		return "integer"
	case KindFloat:
		return "number"
	case KindBool:
		return "boolean"
	case KindAny:
		return "any"
	case KindObject:
		return "object"
	case KindList:
		return "array"
	case KindRecord:
		return "record"
	case KindUnion:
		return "union"
	case KindFile:
		return "file"
	default:
		return "invalid"
	}
}

// InvalidParam records a single constraint violation against an ingress coordinate.
type InvalidParam struct {
	Name   string         `json:"name"`
	Code   string         `json:"code"`
	Reason string         `json:"reason"`
	Params map[string]any `json:"params,omitempty"`
}

// Validator checks incoming data against declared constraints.
type Validator interface {
	Validate(val any, path string) []InvalidParam
}

// Coercer converts raw scalar strings or input representations into typed Go values.
type Coercer interface {
	Coerce(val any) (any, error)
}

// Masker recursively removes undeclared properties from egress response structures.
type Masker interface {
	Mask(val any) any
}

// OpenAPIExporter compiles the schema into an OpenAPI 3.2 / JSON Schema 2020-12 definition.
type OpenAPIExporter interface {
	OpenAPISchema() map[string]any
}

// Schema combines validation, coercion, egress filtering, and specification generation.
type Schema interface {
	Kind() Kind
	Description() string
	Validator
	Coercer
	Masker
	OpenAPIExporter
}

// NamedSchema represents an object schema registered as an OpenAPI #/components/schemas entry.
type NamedSchema interface {
	Schema
	SchemaName() string
	IsNamed() bool
}

// JoinPath concatenates parent and child coordinates using dot notation.
func JoinPath(base, elem string) string {
	if base == "" {
		return elem
	}
	return base + "." + elem
}

var (
	hostnameRegex = regexp.MustCompile(
		`^([a-zA-Z0-9]|[a-zA-Z0-9][a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])(\.([a-zA-Z0-9]|[a-zA-Z0-9][a-zA-Z0-9\-]{0,61}[a-zA-Z0-9]))*$`,
	)
	uuidRegex = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)
)

// ValidateFormat checks a string value against standard RFC semantic format contracts.
func ValidateFormat(format, val string) (code, reason string) {
	switch format {
	case "email":
		if _, err := mail.ParseAddress(val); err != nil {
			return "validation.format.email", "must be a valid email address"
		}
	case "uuid":
		if !uuidRegex.MatchString(val) {
			return "validation.format.uuid", "must be a valid RFC 9562 UUID"
		}
	case "uri":
		u, err := url.ParseRequestURI(val)
		if err != nil || u.Scheme == "" || u.Host == "" {
			return "validation.format.uri", "must be a valid absolute URI"
		}
	case "date-time":
		if _, err := time.Parse(time.RFC3339, val); err != nil {
			return "validation.format.date_time", "must be an RFC 3339 formatted timestamp"
		}
	case "date":
		if _, err := time.Parse("2006-01-02", val); err != nil {
			return "validation.format.date", "must be a date formatted as YYYY-MM-DD"
		}
	case "ipv4":
		ip := net.ParseIP(val)
		if ip == nil || strings.Contains(val, ":") {
			return "validation.format.ipv4", "must be a valid IPv4 address"
		}
	case "ipv6":
		ip := net.ParseIP(val)
		if ip == nil || !strings.Contains(val, ":") {
			return "validation.format.ipv6", "must be a valid IPv6 address"
		}
	case "hostname":
		if len(val) > 253 || !hostnameRegex.MatchString(val) {
			return "validation.format.hostname", "must be a valid RFC 1123 hostname"
		}
	}
	return "", ""
}

// violation constructs an InvalidParam without allocating redundant reason strings.
func violation(name, code string, params ...map[string]any) InvalidParam {
	p := InvalidParam{
		Name: name,
		Code: code,
	}
	if len(params) > 0 {
		p.Params = params[0]
	}
	return p
}
