package engine

import "testing"

func TestTokenizeCyrillic(t *testing.T) {
	terms := tokenize("Привіт Firefox світ")
	if len(terms) < 2 {
		t.Fatalf("expected cyrillic tokens, got %v", terms)
	}
	found := false
	for _, term := range terms {
		if term == "привіт" || term == "світ" {
			found = true
		}
	}
	if !found {
		t.Fatalf("cyrillic not tokenized: %v", terms)
	}
}

func TestNormalizeCyrillic(t *testing.T) {
	if normalizeQuery("ПРИВІТ") != "привіт" {
		t.Fatalf("got %q", normalizeQuery("ПРИВІТ"))
	}
}
