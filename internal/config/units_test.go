package config_test

import (
	"testing"
	"time"

	"github.com/ju4n97/stargo/internal/config"
)

// TestDuration_UnmarshalText verifies parsing of valid and invalid duration representations.
func TestDuration_UnmarshalText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    time.Duration
		wantErr bool
	}{
		{"valid seconds", "5s", 5 * time.Second, false},
		{"valid minutes", "10m", 10 * time.Minute, false},
		{"valid compound", "1h30m", 90 * time.Minute, false},
		{"valid zero", "0s", 0, false},
		{"empty string", "", 0, true},
		{"invalid unit", "5d", 0, true},
		{"non numeric", "ten_seconds", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var d config.Duration
			err := d.UnmarshalText([]byte(tc.input))
			if (err != nil) != tc.wantErr {
				t.Fatalf("UnmarshalText(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr && d.Duration() != tc.want {
				t.Errorf("UnmarshalText(%q) = %v, want %v", tc.input, d.Duration(), tc.want)
			}
		})
	}
}

// TestDuration_MarshalText verifies duration serialization to standard string format.
func TestDuration_MarshalText(t *testing.T) {
	t.Parallel()

	d := config.Duration(15 * time.Second)
	data, err := d.MarshalText()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got, want := string(data), "15s"; got != want {
		t.Errorf("MarshalText() = %q, want %q", got, want)
	}
}

// TestByteSize_UnmarshalText verifies parsing of decimal, binary, and edge-case byte sizes.
func TestByteSize_UnmarshalText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		input   string
		want    int64
		wantErr bool
	}{
		// Decimal (SI powers of 1000)
		{"decimal B", "500B", 500, false},
		{"decimal KB", "10KB", 10 * 1000, false},
		{"decimal MB", "5MB", 5 * 1000 * 1000, false},
		{"decimal GB", "2GB", 2 * 1000 * 1000 * 1000, false},
		{"decimal TB", "1TB", 1000 * 1000 * 1000 * 1000, false},

		// Binary (IEC powers of 1024)
		{"binary KiB", "10KiB", 10 * 1024, false},
		{"binary MiB", "5MiB", 5 * 1024 * 1024, false},
		{"binary GiB", "2GiB", 2 * 1024 * 1024 * 1024, false},
		{"binary TiB", "1TiB", 1024 * 1024 * 1024 * 1024, false},

		// Variations and edge cases
		{"bare number defaults to bytes", "2048", 2048, false},
		{"case-insensitive lower", "10kib", 10 * 1024, false},
		{"case-insensitive mixed", "2Gib", 2 * 1024 * 1024 * 1024, false},
		{"whitespace tolerance", "  16  MB  ", 16 * 1000 * 1000, false},
		{"zero bytes", "0", 0, false},

		// Errors
		{"empty string", "", 0, true},
		{"whitespace only", "   ", 0, true},
		{"missing number", "MB", 0, true},
		{"negative number", "-10MB", 0, true},
		{"invalid unit", "10XB", 0, true},
		{"decimal point unsupported", "1.5MB", 0, true},
		{"overflow max int64", "9999999999999999999TB", 0, true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var b config.ByteSize
			err := b.UnmarshalText([]byte(tc.input))
			if (err != nil) != tc.wantErr {
				t.Fatalf("UnmarshalText(%q) error = %v, wantErr %v", tc.input, err, tc.wantErr)
			}
			if !tc.wantErr && b.Bytes() != tc.want {
				t.Errorf("UnmarshalText(%q) = %d bytes, want %d bytes", tc.input, b.Bytes(), tc.want)
			}
		})
	}
}

// TestByteSize_MarshalText verifies serializing byte size as an integer byte count.
func TestByteSize_MarshalText(t *testing.T) {
	t.Parallel()

	b := config.ByteSize(4096)
	data, err := b.MarshalText()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if got, want := string(data), "4096"; got != want {
		t.Errorf("MarshalText() = %q, want %q", got, want)
	}
}
