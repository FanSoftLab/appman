// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"strings"
)

// tokenize splits text into terms for BM25 indexing.
// Uses simple word boundary splitting on non-alphanumeric characters.
func tokenize(text string) []string {
	if text == "" {
		return nil
	}
	// Lowercase for case-insensitive matching
	text = strings.ToLower(text)
	// Split on non-alphanumeric (keep alphanumeric sequences)
	var terms []string
	var current strings.Builder
	for _, r := range text {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				term := current.String()
				if len(term) >= 2 { // Skip very short terms
					terms = append(terms, term)
				}
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		term := current.String()
		if len(term) >= 2 {
			terms = append(terms, term)
		}
	}
	return terms
}

// stripTags removes HTML/XML tags from a string.
func stripTags(s string) string {
	var b strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			b.WriteRune(r)
		}
	}
	return strings.Join(strings.Fields(b.String()), " ")
}

// splitByWidth splits a string into lines of maximum width.
func splitByWidth(str string, size int) []string {
	if size < 8 {
		size = 40
	}
	runes := []rune(str)
	var out []string
	for i := 0; i < len(runes); i += size {
		end := i + size
		if end > len(runes) {
			end = len(runes)
		}
		out = append(out, string(runes[i:end]))
	}
	return out
}

// trunc truncates a string to max runes, adding ellipsis if needed.
func trunc(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	if max <= 1 {
		return string(r[:max])
	}
	return string(r[:max-1]) + "…"
}

// minInt returns the minimum of two integers.
func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// maxInt returns the maximum of two integers.
func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// minUint32 returns the minimum of two uint32.
func minUint32(a, b uint32) uint32 {
	if a < b {
		return a
	}
	return b
}