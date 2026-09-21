package cliutil

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"
)

var (
	errNilWriter        = errors.New("table writer is nil")
	errNoColumns        = errors.New("table must have at least one column")
	errInvalidRowLength = errors.New("table row has incorrect number of columns")
)

// PrintTable formats tabular data into aligned plain text with 2-space padding.
//
// Every row must have the same length as headers. Any tabs or line breaks inside cells
// get cleaned up into spaces so the columns don't break.
func PrintTable(w io.Writer, headers []string, rows [][]string) error {
	if w == nil {
		return errNilWriter
	}
	if len(headers) == 0 {
		return errNoColumns
	}

	// Validate row lengths before touching the output writer
	for i, row := range rows {
		if len(row) != len(headers) {
			return fmt.Errorf(
				"row %d: %w: got %d columns, want %d",
				i,
				errInvalidRowLength,
				len(row),
				len(headers),
			)
		}
	}

	var buf bytes.Buffer
	// Minwidth 0, tabwidth 0, padding 2, padchar ' ', flags 0
	tw := tabwriter.NewWriter(&buf, 0, 0, 2, ' ', 0)

	if _, err := fmt.Fprintln(tw, formatRow(headers)); err != nil {
		return fmt.Errorf("write table header: %w", err)
	}

	for i, row := range rows {
		if _, err := fmt.Fprintln(tw, formatRow(row)); err != nil {
			return fmt.Errorf("write table row %d: %w", i, err)
		}
	}

	if err := tw.Flush(); err != nil {
		return fmt.Errorf("flush table: %w", err)
	}

	// Tabwriter leaves trailing spaces when the last cell in a row is empty.
	// Trim right spaces per line so lines end cleanly with \n.
	lines := strings.Split(buf.String(), "\n")
	for i, line := range lines {
		if i == len(lines)-1 && line == "" {
			break
		}
		trimmed := strings.TrimRight(line, " ")
		if _, err := fmt.Fprintln(w, trimmed); err != nil {
			return err
		}
	}

	return nil
}

// formatRow creates a clean copy of the row's values without mutating the input slice.
func formatRow(columns []string) string {
	sanitized := make([]string, len(columns))
	for i, col := range columns {
		sanitized[i] = sanitizeCell(col)
	}
	return strings.Join(sanitized, "\t")
}

// sanitizeCell swaps tabs and newline characters for plain spaces.
func sanitizeCell(value string) string {
	return strings.NewReplacer(
		"\t", " ",
		"\r", " ",
		"\n", " ",
	).Replace(value)
}
