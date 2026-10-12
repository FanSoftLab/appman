package githubutil

import (
	"os"
	"testing"
)

func TestTokenFromEnvPriority(t *testing.T) {
	os.Unsetenv("GITHUB_TOKEN")
	os.Unsetenv("GH_TOKEN")
	os.Unsetenv("APPMAN_GITHUB_TOKEN")
	SetConfigToken("")
	if TokenFromEnv() != "" {
		t.Fatal("expected empty")
	}
	t.Setenv("APPMAN_GITHUB_TOKEN", "a")
	if TokenFromEnv() != "a" {
		t.Fatalf("got %q", TokenFromEnv())
	}
	t.Setenv("GH_TOKEN", "b")
	if TokenFromEnv() != "b" {
		t.Fatalf("GH should win over APPMAN, got %q", TokenFromEnv())
	}
	t.Setenv("GITHUB_TOKEN", "c")
	if TokenFromEnv() != "c" {
		t.Fatalf("GITHUB_TOKEN should win, got %q", TokenFromEnv())
	}
}

func TestTokenConfigFallback(t *testing.T) {
	os.Unsetenv("GITHUB_TOKEN")
	os.Unsetenv("GH_TOKEN")
	os.Unsetenv("APPMAN_GITHUB_TOKEN")
	SetConfigToken("from-config")
	if Token() != "from-config" {
		t.Fatalf("Token() = %q, want from-config", Token())
	}
	if TokenSource() != "config" {
		t.Fatalf("TokenSource = %q", TokenSource())
	}
	t.Setenv("GITHUB_TOKEN", "from-env")
	if Token() != "from-env" {
		t.Fatalf("env should override config, got %q", Token())
	}
	if TokenSource() != "env" {
		t.Fatalf("TokenSource = %q", TokenSource())
	}
	SetConfigToken("")
}

func TestHasToken(t *testing.T) {
	os.Unsetenv("GITHUB_TOKEN")
	os.Unsetenv("GH_TOKEN")
	os.Unsetenv("APPMAN_GITHUB_TOKEN")
	SetConfigToken("")
	if HasToken() {
		t.Error("expected false")
	}
	SetConfigToken("x")
	if !HasToken() {
		t.Error("expected true from config")
	}
	SetConfigToken("")
}

func TestMaskToken(t *testing.T) {
	if MaskToken("") != "(not set)" {
		t.Fatal(MaskToken(""))
	}
	if MaskToken("short") != "****" {
		t.Fatal(MaskToken("short"))
	}
	full := "ghp_abcdefghijklmnop"
	m := MaskToken(full)
	if m == full {
		t.Fatalf("token not masked: %q", m)
	}
	if len(m) >= len(full) {
		t.Fatalf("mask too long: %q", m)
	}
}
