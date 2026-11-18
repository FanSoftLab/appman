// Package helpers — version comparison for AppImage update decisions.
package helpers

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

var (
	// Matches leading "v" and extracts numeric segments, e.g. v1.2.3-beta → 1,2,3
	semverCore = regexp.MustCompile(`(?i)^v?(\d+)(?:\.(\d+))?(?:\.(\d+))?(?:\.(\d+))?`)
	// Rough date layouts used in published_at fields
	dateLayouts = []string{
		time.RFC3339,
		time.RFC3339Nano,
		"2006-01-02 15:04:05.999999999 -0700 MST",
		"2006-01-02 15:04:05 -0700 MST",
		"2006-01-02T15:04:05Z",
		"2006-01-02",
	}
)

// CompareVersions compares two version tags.
// Returns:
//
//	-1 if a < b (b is newer)
//	 0 if equal / incomparable treated as equal when both empty
//	+1 if a > b (a is newer)
//
// Strategy: semver-like numeric segments first; if that fails, string equality;
// optional published dates can break ties via CompareVersionsWithDates.
func CompareVersions(a, b string) int {
	a = strings.TrimSpace(a)
	b = strings.TrimSpace(b)
	if a == b {
		return 0
	}
	if a == "" {
		return -1
	}
	if b == "" {
		return 1
	}

	as, aok := parseSemverParts(a)
	bs, bok := parseSemverParts(b)
	if aok && bok {
		return compareIntSlices(as, bs)
	}

	// Fallback: case-insensitive string compare is not meaningful for versions;
	// treat unequal non-semver tags as "different" → caller may use dates.
	if strings.EqualFold(a, b) {
		return 0
	}
	// Unknown ordering: prefer treating remote (b) as newer only when explicitly different
	// Return 0 so Force is required to reinstall same unknown scheme; for updates
	// IsNewer will use dates when provided.
	return 0
}

// IsNewer reports whether candidate is newer than current.
// If version comparison is inconclusive (0) and dates are provided, uses dates.
// force=true treats any different version tag as newer.
func IsNewer(currentVer, candidateVer, currentDate, candidateDate string, force bool) bool {
	if force && !strings.EqualFold(strings.TrimSpace(currentVer), strings.TrimSpace(candidateVer)) {
		return true
	}
	if force && currentVer == candidateVer {
		return true // reinstall same version
	}

	cmp := CompareVersions(currentVer, candidateVer)
	if cmp < 0 {
		return true
	}
	if cmp > 0 {
		return false
	}

	// Equal or incomparable versions — try dates
	ct := parseDate(currentDate)
	nt := parseDate(candidateDate)
	if !ct.IsZero() && !nt.IsZero() {
		return nt.After(ct)
	}

	// Same version string → not newer (unless force handled above)
	if strings.EqualFold(strings.TrimSpace(currentVer), strings.TrimSpace(candidateVer)) {
		return false
	}

	// Different non-semver tags without dates: assume candidate is an update
	// (e.g. "continuous" builds that change binary but keep same tag is force-only)
	return currentVer != "" && candidateVer != "" && currentVer != candidateVer
}

func parseSemverParts(v string) ([]int, bool) {
	// Strip common suffixes after core: -beta, _linux, etc. — match core only
	m := semverCore.FindStringSubmatch(v)
	if m == nil {
		return nil, false
	}
	// Reject pure digits with 5+ digits (date-like: 20240101) — allow single major version
	// Require at least one dot, v prefix, OR single digit major version (< 5 digits)
	matched := m[0]
	if strings.Contains(matched, ".") || strings.HasPrefix(strings.ToLower(v), "v") {
		// has dot or v prefix - valid
	} else if len(matched) <= 4 {
		// single number with <= 4 digits (e.g., "1", "12", "123", "1234") - valid major version
	} else {
		// 5+ digits without dot - likely date-like
		return nil, false
	}
	parts := make([]int, 0, 4)
	for i := 1; i < len(m); i++ {
		if m[i] == "" {
			break // Stop at first missing part
		}
		n, err := strconv.Atoi(m[i])
		if err != nil {
			return nil, false
		}
		parts = append(parts, n)
	}
	return parts, true
}

func compareIntSlices(a, b []int) int {
	n := len(a)
	if len(b) > n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		ai, bi := 0, 0
		if i < len(a) {
			ai = a[i]
		}
		if i < len(b) {
			bi = b[i]
		}
		if ai < bi {
			return -1
		}
		if ai > bi {
			return 1
		}
	}
	return 0
}

func parseDate(s string) time.Time {
	s = strings.TrimSpace(s)
	if s == "" {
		return time.Time{}
	}
	for _, layout := range dateLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Time{}
}

// DeriveAssetPattern extracts stable variant tokens from an asset filename
// (architecture, OS, libc) so updates can match the same build family after
// a version bump changes the full filename.
//
// Example: "bruno_4.2.0_arm64_linux.AppImage" → ["arm64","linux"]
func DeriveAssetPattern(assetName string) []string {
	if assetName == "" {
		return nil
	}
	base := strings.TrimSuffix(assetName, ".AppImage")
	base = strings.TrimSuffix(base, ".appimage")
	lower := strings.ToLower(base)

	variantTokens := map[string]bool{
		"x86_64": true, "amd64": true, "x64": true,
		"aarch64": true, "arm64": true, "armhf": true, "armv7": true,
		"i386": true, "i686": true, "x86": true,
		"linux": true, "ubuntu": true,
		"musl": true, "glibc": true,
		"static": true, "portable": true,
		"nvidia": true, "cuda": true,
	}

	var out []string
	seen := make(map[string]bool)

	// First, check for compound tokens (multi-part like x86_64)
	compoundTokens := []string{"x86_64", "aarch64", "arm64", "armhf", "armv7", "i386", "i686"}
	for _, ct := range compoundTokens {
		if variantTokens[ct] && strings.Contains(lower, ct) && !seen[ct] {
			out = append(out, ct)
			seen[ct] = true
			// Also mark substrings as seen to avoid duplicates from splitting
			if ct == "x86_64" {
				seen["x86"] = true
				seen["64"] = true
			}
		}
	}

	// Split on common separators for remaining single-part tokens
	seps := func(r rune) bool {
		return r == '_' || r == '-' || r == '.' || r == ' '
	}
	parts := strings.FieldsFunc(lower, seps)

	for _, p := range parts {
		// Skip pure version-like segments
		if semverCore.MatchString(p) {
			continue
		}
		if variantTokens[p] && !seen[p] {
			out = append(out, p)
			seen[p] = true
		}
	}
	return out
}

// MatchAssetPattern returns true if name contains all pattern tokens.
func MatchAssetPattern(name string, pattern []string) bool {
	if len(pattern) == 0 {
		return false
	}
	lower := strings.ToLower(name)
	for _, t := range pattern {
		if !strings.Contains(lower, strings.ToLower(t)) {
			return false
		}
	}
	return true
}

// LooksLikeVersionToken reports whether s looks like a version segment (1.2.3, v4, 20240101).
func LooksLikeVersionToken(s string) bool {
	s = strings.TrimSpace(strings.ToLower(s))
	s = strings.TrimPrefix(s, "v")
	if s == "" {
		return false
	}
	// Must match entire string as semver (no extra suffixes like -beta)
	if semverCore.MatchString(s) && semverCore.FindString(s) == s {
		return true
	}
	// pure digits date-like or build number
	allDigit := true
	for _, r := range s {
		if r < '0' || r > '9' {
			allDigit = false
			break
		}
	}
	return allDigit && len(s) >= 1
}
