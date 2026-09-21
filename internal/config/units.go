package config

import (
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
)

// Duration represents a time duration parsed from a human-readable string.
type Duration time.Duration

// Duration returns the underlying time.Duration.
func (d Duration) Duration() time.Duration {
	return time.Duration(d)
}

// String returns the duration formatted as a standard duration string.
func (d Duration) String() string {
	return time.Duration(d).String()
}

// UnmarshalText parses a standard Go duration string.
func (d *Duration) UnmarshalText(text []byte) error {
	value, err := time.ParseDuration(string(text))
	if err != nil {
		return fmt.Errorf("invalid duration %q: %w", text, err)
	}

	*d = Duration(value)
	return nil
}

// MarshalText formats the duration as a standard Go duration string.
func (d Duration) MarshalText() ([]byte, error) {
	return []byte(time.Duration(d).String()), nil
}

// ByteSize represents a size in bytes parsed from a human-readable string.
type ByteSize int64

// Bytes returns the size as an int64 number of bytes.
func (b ByteSize) Bytes() int64 {
	return int64(b)
}

// String returns the byte size formatted as an integer byte count with unit "B".
func (b ByteSize) String() string {
	return strconv.FormatInt(int64(b), 10) + "B"
}

const (
	kiloByte int64 = 1000
	megaByte       = 1000 * kiloByte
	gigaByte       = 1000 * megaByte
	teraByte       = 1000 * gigaByte

	kibiByte int64 = 1 << 10
	mebiByte       = 1 << 20
	gibiByte       = 1 << 30
	tebiByte       = 1 << 40
)

// UnmarshalText parses a human-readable byte size supporting decimal (SI: B, KB, MB, GB, TB)
// and binary (IEC: KiB, MiB, GiB, TiB) units. Units are case-insensitive.
func (b *ByteSize) UnmarshalText(text []byte) error {
	raw := strings.TrimSpace(string(text))
	if raw == "" {
		return errors.New("byte size must not be empty")
	}

	i := 0
	for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
		i++
	}

	if i == 0 {
		return fmt.Errorf("invalid byte size %q", raw)
	}

	value, err := strconv.ParseInt(raw[:i], 10, 64)
	if err != nil {
		return fmt.Errorf("invalid byte size %q: %w", raw, err)
	}

	unit := strings.ToUpper(strings.TrimSpace(raw[i:]))

	var multiplier int64

	switch unit {
	case "", "B":
		multiplier = 1
	case "KB":
		multiplier = kiloByte
	case "KIB":
		multiplier = kibiByte
	case "MB":
		multiplier = megaByte
	case "MIB":
		multiplier = mebiByte
	case "GB":
		multiplier = gigaByte
	case "GIB":
		multiplier = gibiByte
	case "TB":
		multiplier = teraByte
	case "TIB":
		multiplier = tebiByte
	default:
		return fmt.Errorf("invalid byte size unit %q", unit)
	}

	if value > math.MaxInt64/multiplier {
		return fmt.Errorf("byte size %q overflows int64", raw)
	}

	*b = ByteSize(value * multiplier)

	return nil
}

// MarshalText formats the byte size as an integer number of bytes.
func (b ByteSize) MarshalText() ([]byte, error) {
	return []byte(strconv.FormatInt(int64(b), 10)), nil
}
