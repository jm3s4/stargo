package schema_test

import (
	"testing"

	"github.com/ju4n97/stargo/internal/schema"
)

// TestKind_String verifies canonical human-readable string values for all Kind variants.
func TestKind_String(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind schema.Kind
		want string
	}{
		{schema.KindString, "string"},
		{schema.KindInt, "integer"},
		{schema.KindFloat, "number"},
		{schema.KindBool, "boolean"},
		{schema.KindAny, "any"},
		{schema.KindObject, "object"},
		{schema.KindList, "array"},
		{schema.KindRecord, "record"},
		{schema.KindUnion, "union"},
		{schema.KindFile, "file"},
		{schema.KindInvalid, "invalid"},
		{schema.Kind(999), "invalid"},
	}

	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()

			if got := tc.kind.String(); got != tc.want {
				t.Errorf("String() = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestJoinPath verifies dot-notation coordinate formatting for nested validation errors.
func TestJoinPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		base string
		elem string
		want string
	}{
		{"", "body", "body"},
		{"body", "user", "body.user"},
		{"body.user", "email", "body.user.email"},
		{"query", "page", "query.page"},
	}

	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()

			if got := schema.JoinPath(tc.base, tc.elem); got != tc.want {
				t.Errorf("JoinPath(%q, %q) = %q, want %q", tc.base, tc.elem, got, tc.want)
			}
		})
	}
}

// TestValidateFormat_AllRFCStandards verifies semantic format validation per RFC specifications.
func TestValidateFormat_AllRFCStandards(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format   string
		value    string
		wantCode string
	}{
		// RFC 5322 Email
		{"email", "user@example.com", ""},
		{"email", "not-an-email", "validation.format.email"},

		// RFC 9562 UUID
		{"uuid", "0191eb5a-7360-7a09-9fd8-fa76b2512f6b", ""},
		{"uuid", "00000000-0000-0000-0000-000000000000", ""},
		{"uuid", "not-a-valid-uuid-format-here", "validation.format.uuid"},

		// RFC 3986 URI
		{"uri", "https://api.example.com/v1/users", ""},
		{"uri", "/relative/path", "validation.format.uri"},
		{"uri", "not a uri", "validation.format.uri"},

		// RFC 3339 Date-Time
		{"date-time", "2026-09-19T05:30:00Z", ""},
		{"date-time", "2026-09-19T05:30:00+02:00", ""},
		{"date-time", "2026-09-19", "validation.format.date_time"},

		// Date (YYYY-MM-DD)
		{"date", "2026-09-19", ""},
		{"date", "2026-13-40", "validation.format.date"},
		{"date", "19-09-2026", "validation.format.date"},

		// IPv4
		{"ipv4", "127.0.0.1", ""},
		{"ipv4", "255.255.255.255", ""},
		{"ipv4", "256.0.0.1", "validation.format.ipv4"},
		{"ipv4", "::1", "validation.format.ipv4"},

		// IPv6
		{"ipv6", "::1", ""},
		{"ipv6", "2001:0db8:85a3::8a2e:0370:7334", ""},
		{"ipv6", "192.168.1.1", "validation.format.ipv6"},

		// RFC 1123 Hostname
		{"hostname", "api.service.internal", ""},
		{"hostname", "localhost", ""},
		{"hostname", "-invalid-.com", "validation.format.hostname"},
	}

	for _, tc := range tests {
		t.Run(tc.format+"_"+tc.value, func(t *testing.T) {
			t.Parallel()

			code, _ := schema.ValidateFormat(tc.format, tc.value)
			if code != tc.wantCode {
				t.Errorf("ValidateFormat(%q, %q) code = %q, want %q", tc.format, tc.value, code, tc.wantCode)
			}
		})
	}
}
