// Package engine provides a high-performance fuzzy search engine for Appman catalog entries.
package engine

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// normalizeQuery prepares text for indexing/search: NFC + lowercase.
// Works for Latin and Cyrillic (and other Unicode scripts).
func normalizeQuery(text string) string {
	return strings.ToLower(norm.NFC.String(text))
}

// tokenize splits text into terms for BM25 indexing.
// Accepts any Unicode letter or digit (Cyrillic, Latin, etc.).
func tokenize(text string) []string {
	if text == "" {
		return nil
	}
	text = normalizeQuery(text)
	var terms []string
	var current strings.Builder
	flush := func() {
		if current.Len() == 0 {
			return
		}
		term := current.String()
		// Allow single-rune CJK etc., but keep min 1; for Latin/Cyrillic min 2 is fine
		r := []rune(term)
		if len(r) >= 1 {
			terms = append(terms, term)
		}
		current.Reset()
	}
	for _, r := range text {
		if unicode.IsLetter(r) || unicode.IsNumber(r) {
			current.WriteRune(r)
		} else {
			flush()
		}
	}
	flush()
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
