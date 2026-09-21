package cliutil

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
)

func TestPrintTable(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers []string
		rows    [][]string
		want    string
	}{
		{
			name:    "multiple rows",
			headers: []string{"METHOD", "PATH", "TAG"},
			rows: [][]string{
				{"GET", "/users", "users"},
				{"POST", "/users", "users"},
				{"DELETE", "/users/{id}", "-"},
			},
			want: "" +
				"METHOD  PATH         TAG\n" +
				"GET     /users       users\n" +
				"POST    /users       users\n" +
				"DELETE  /users/{id}  -\n",
		},
		{
			name:    "no rows",
			headers: []string{"NAME", "VALUE"},
			want:    "NAME  VALUE\n",
		},
		{
			name:    "empty cells",
			headers: []string{"NAME", "VALUE"},
			rows: [][]string{
				{"foo", ""},
				{"", "bar"},
			},
			want: "" +
				"NAME  VALUE\n" +
				"foo\n" +
				"      bar\n",
		},
		{
			name:    "special whitespace is sanitized",
			headers: []string{"NAME", "VALUE"},
			rows: [][]string{
				{"foo\tbar", "hello\nworld"},
				{"a\rb", "c"},
			},
			want: "" +
				"NAME     VALUE\n" +
				"foo bar  hello world\n" +
				"a b      c\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var buf bytes.Buffer

			err := PrintTable(&buf, tt.headers, tt.rows)
			if err != nil {
				t.Fatalf("PrintTable() error = %v", err)
			}

			if got := buf.String(); got != tt.want {
				t.Errorf("PrintTable() output:\n%s\nwant:\n%s", got, tt.want)
			}
		})
	}
}

func TestPrintTableNilWriter(t *testing.T) {
	t.Parallel()

	err := PrintTable(nil, []string{"NAME"}, nil)
	if !errors.Is(err, errNilWriter) {
		t.Fatalf("PrintTable() error = %v, want %v", err, errNilWriter)
	}
}

func TestPrintTableNoColumns(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := PrintTable(&buf, nil, nil)
	if !errors.Is(err, errNoColumns) {
		t.Fatalf("PrintTable() error = %v, want %v", err, errNoColumns)
	}
}

func TestPrintTableInvalidRowLength(t *testing.T) {
	t.Parallel()

	var buf bytes.Buffer

	err := PrintTable(
		&buf,
		[]string{"NAME", "VALUE"},
		[][]string{
			{"foo"},
		},
	)
	if err == nil {
		t.Fatal("PrintTable() error = nil, want error")
	}

	if !errors.Is(err, errInvalidRowLength) {
		t.Fatalf("PrintTable() error = %v, want %v", err, errInvalidRowLength)
	}

	// Validation happens before anything is written
	if got := buf.String(); got != "" {
		t.Errorf("output = %q, want empty output", got)
	}
}

func TestPrintTableDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	headers := []string{"NAME", "VALUE"}
	rows := [][]string{
		{"foo\tbar", "hello\nworld"},
	}

	originalHeaders := append([]string(nil), headers...)
	originalRows := make([][]string, len(rows))
	for i := range rows {
		originalRows[i] = append([]string(nil), rows[i]...)
	}

	var buf bytes.Buffer

	if err := PrintTable(&buf, headers, rows); err != nil {
		t.Fatalf("PrintTable() error = %v", err)
	}

	if !equalStrings(headers, originalHeaders) {
		t.Errorf("headers mutated: got %#v, want %#v", headers, originalHeaders)
	}

	for i := range rows {
		if !equalStrings(rows[i], originalRows[i]) {
			t.Errorf(
				"row %d mutated: got %#v, want %#v",
				i,
				rows[i],
				originalRows[i],
			)
		}
	}
}

func TestPrintTableWriterError(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("write failed")
	w := &errorWriter{err: wantErr}

	err := PrintTable(w, []string{"NAME"}, [][]string{
		{"foo"},
	})
	if err == nil {
		t.Fatal("PrintTable() error = nil, want error")
	}

	if !errors.Is(err, wantErr) {
		t.Fatalf("PrintTable() error = %v, want %v", err, wantErr)
	}
}

func TestSanitizeCell(t *testing.T) {
	t.Parallel()

	tests := []struct {
		input string
		want  string
	}{
		{
			input: "hello",
			want:  "hello",
		},
		{
			input: "hello\tworld",
			want:  "hello world",
		},
		{
			input: "hello\nworld",
			want:  "hello world",
		},
		{
			input: "hello\rworld",
			want:  "hello world",
		},
		{
			input: "a\tb\nc\rd",
			want:  "a b c d",
		},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			t.Parallel()

			if got := sanitizeCell(tt.input); got != tt.want {
				t.Errorf("sanitizeCell() = %q, want %q", got, tt.want)
			}
		})
	}
}

type errorWriter struct {
	err error
}

func (w *errorWriter) Write([]byte) (int, error) {
	return 0, w.err
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

var _ io.Writer = (*errorWriter)(nil)

func TestPrintTableOutputIsDeterministic(t *testing.T) {
	t.Parallel()

	var outputs []string

	for i := 0; i < 10; i++ {
		var buf bytes.Buffer

		err := PrintTable(
			&buf,
			[]string{"B", "A", "C"},
			[][]string{
				{"2", "1", "3"},
				{"5", "4", "6"},
			},
		)
		if err != nil {
			t.Fatalf("PrintTable() error = %v", err)
		}

		outputs = append(outputs, buf.String())
	}

	for i := 1; i < len(outputs); i++ {
		if outputs[i] != outputs[0] {
			t.Fatalf("output %d differs from output 0", i)
		}
	}

	if !strings.Contains(outputs[0], "B  A  C") {
		t.Fatalf("unexpected output:\n%s", outputs[0])
	}
}
