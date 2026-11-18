package helpers

import (
	"strings"
	"time"
)

// NowRFC3339 returns the current local time as RFC3339 (stable for storage).
func NowRFC3339() string {
	return time.Now().Format(time.RFC3339)
}

// ParseFlexibleTime parses common timestamp formats used in appman indexes,
// including Go's default time.String() output (with optional monotonic suffix).
func ParseFlexibleTime(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}

	// Strip monotonic clock suffix: " ... m=+6.236951349"
	if i := strings.Index(s, " m="); i >= 0 {
		s = strings.TrimSpace(s[:i])
	}

	// Layouts with explicit timezone - use time.Parse (UTC)
	tzLayouts := []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05.999999999 -0700 -0700",
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02 15:04:05 -0700",
	}
	for _, layout := range tzLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}

	// Layouts without timezone but with time component - use local timezone
	localLayouts := []string{
		"2006-01-02 15:04:05.999999999",
		"2006-01-02 15:04:05",
		"2006-01-02 15:04",
	}
	for _, layout := range localLayouts {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t
		}
	}

	// Date-only - use UTC (no timezone info, dates are typically UTC in indexes)
	if t, err := time.Parse("2006-01-02", s); err == nil {
		return t
	}

	return time.Time{}
}

// FormatDisplayTime formats a stored timestamp for terminal display.
// Uses the local timezone and a compact "YYYY-MM-DD HH:MM" form.
// Returns "—" for empty/unparseable values.
func FormatDisplayTime(s string) string {
	if strings.TrimSpace(s) == "" {
		return "—"
	}
	t := ParseFlexibleTime(s)
	if t.IsZero() {
		// Fallback: show trimmed raw string without monotonic noise
		if i := strings.Index(s, " m="); i >= 0 {
			s = strings.TrimSpace(s[:i])
		}
		return s
	}
	return t.In(time.Local).Format("2006-01-02 15:04")
}
