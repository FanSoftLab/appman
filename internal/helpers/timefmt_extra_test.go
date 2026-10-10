// Package helpers provides additional tests for the time formatting utilities.
package helpers

import (
	"strings"
	"testing"
	"time"
)

func TestNowRFC3339(t *testing.T) {
	result := NowRFC3339()

	// Should be a valid RFC3339 timestamp
	if result == "" {
		t.Error("NowRFC3339 should not return empty string")
	}

	// Try parsing it back
	parsed, err := time.Parse(time.RFC3339, result)
	if err != nil {
		t.Errorf("NowRFC3339 returned invalid RFC3339: %v", err)
	}

	// Should be recent (within a few seconds)
	if time.Since(parsed) > 5*time.Second {
		t.Errorf("NowRFC3339 returned old timestamp: %v", parsed)
	}
}

func TestParseFlexibleTime(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected time.Time
	}{
		{"RFC3339Nano", "2024-01-01T12:00:00.123456789Z", time.Date(2024, 1, 1, 12, 0, 0, 123456789, time.UTC)},
		{"RFC3339", "2024-01-01T12:00:00Z", time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)},
		{"with monotonic", "2024-01-01 12:00:00.123456789 -0700 MST m=+1.234567890", time.Date(2024, 1, 1, 19, 0, 0, 123456789, time.UTC)},
		{"date only", "2024-01-01", time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)},
		{"with seconds", "2024-01-01 12:00:00", time.Date(2024, 1, 1, 12, 0, 0, 0, time.Local)},
		{"empty", "", time.Time{}},
		{"whitespace", "  ", time.Time{}},
		{"invalid", "not-a-date", time.Time{}},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := ParseFlexibleTime(tc.input)
			if !result.Equal(tc.expected) {
				t.Errorf("ParseFlexibleTime(%q) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

func TestFormatDisplayTime(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected string // We check prefix since exact time depends on locale
	}{
		{"RFC3339", "2024-01-01T12:00:00Z", "2024-01-01"},
		{"with monotonic", "2024-01-01 12:00:00.123 -0700 MST m=+1.234", "2024-01-01"},
		{"date only", "2024-01-01", "2024-01-01"},
		{"empty", "", "—"},
		{"whitespace", "  ", "—"},
		{"invalid", "not-a-date", "not-a-date"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := FormatDisplayTime(tc.input)
			if tc.input == "" || strings.TrimSpace(tc.input) == "" {
				if result != "—" {
					t.Errorf("FormatDisplayTime(%q) = %q, want %q", tc.input, result, "—")
				}
				return
			}

			if tc.expected == "not-a-date" {
				// Invalid input returns the raw string (trimmed)
				if result != tc.input {
					t.Errorf("FormatDisplayTime(%q) = %q, want %q", tc.input, result, tc.input)
				}
				return
			}

			// Check date prefix
			if len(result) < 10 || result[:10] != tc.expected {
				t.Errorf("FormatDisplayTime(%q) = %q, expected date prefix %s", tc.input, result, tc.expected)
			}
		})
	}
}

func TestFormatDisplayTimeMonotonicStripped(t *testing.T) {
	input := "2024-01-01 12:00:00.123456789 -0700 MST m=+6.236951349"
	result := FormatDisplayTime(input)

	// Should not contain monotonic suffix
	if strings.Contains(result, "m=") {
		t.Errorf("FormatDisplayTime should strip monotonic suffix: %q", result)
	}

	// Should contain date
	if !strings.HasPrefix(result, "2024-01-01") {
		t.Errorf("FormatDisplayTime should preserve date: %q", result)
	}
}

func TestFormatDisplayTimeFallback(t *testing.T) {
	// Input that can't be parsed but has monotonic suffix
	input := "custom-format m=+1.234"
	result := FormatDisplayTime(input)

	// Should strip monotonic and return trimmed raw string
	expected := "custom-format"
	if result != expected {
		t.Errorf("FormatDisplayTime(%q) = %q, want %q", input, result, expected)
	}
}
