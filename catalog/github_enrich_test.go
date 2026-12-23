package catalog

import (
	"context"
	"strings"
	"testing"
)

func TestNormalizeTopicsEnrich(t *testing.T) {
	in := []string{" appimage ", "Linux", "appimage", "utility", ""}
	out := normalizeTopics(in)
	if len(out) != 3 {
		t.Fatalf("normalizeTopics len = %d, want 3: %v", len(out), out)
	}
	if out[0] != "appimage" && out[0] != "Linux" {
		t.Errorf("unexpected first topic %q", out[0])
	}
}

func TestNormalizeTopicsEnrichLimit(t *testing.T) {
	in := make([]string, 20)
	for i := range in {
		in[i] = "t" + string(rune('a'+i))
	}
	out := normalizeTopics(in)
	if len(out) > 12 {
		t.Errorf("expected max 12 topics, got %d", len(out))
	}
}

func TestEnrichEntryFromGitHubValidation(t *testing.T) {
	testCases := []struct {
		name      string
		entry     *Entry
		wantError bool
	}{
		{name: "nil entry", entry: nil, wantError: true},
		{name: "not github", entry: &Entry{ID: "a", Source: Source{Type: "url", URL: "https://x"}}, wantError: true},
		{name: "empty slug", entry: &Entry{ID: "a", Source: Source{Type: "github", Slug: ""}}, wantError: true},
		{name: "bad slug", entry: &Entry{ID: "a", Source: Source{Type: "github", Slug: "noslash"}}, wantError: true},
	}
	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := EnrichEntryFromGitHub(context.Background(), tc.entry)
			if tc.wantError && err == nil {
				t.Error("expected error")
			}
			if !tc.wantError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

func TestTruncateSummary(t *testing.T) {
	if TruncateSummary("hello\nworld", 20) != "hello world" {
		t.Errorf("got %q", TruncateSummary("hello\nworld", 20))
	}
	long := strings.Repeat("あ", 80)
	out := TruncateSummary(long, 20)
	if len([]rune(out)) != 20 {
		t.Errorf("rune len = %d, want 20 (%q)", len([]rune(out)), out)
	}
	if !strings.HasSuffix(out, "…") {
		t.Errorf("expected ellipsis: %q", out)
	}
	if TruncateSummary("  short  ", 72) != "short" {
		t.Errorf("trim failed")
	}
}

func TestFormatPersonalListLine(t *testing.T) {
	e := Entry{
		Executable: "photocraft",
		Version:    "v0.7.0",
		Summary:    "Line1\nLine2 more text that should be single line",
		Categories: []string{"graphics", "photo"},
		Source:     Source{Type: "github", Slug: "storytold/photocraft"},
	}
	out := FormatPersonalListLine(e, 16)
	if strings.Count(out, "\n") < 1 {
		t.Errorf("expected multi-line block: %s", out)
	}
	if strings.Contains(out, "\nLine2") {
		t.Errorf("summary should be single line: %s", out)
	}
	if !strings.Contains(out, "v0.7.0") {
		t.Error("missing version")
	}
	if !strings.Contains(out, "github:storytold/photocraft") {
		t.Error("missing source")
	}
	if !strings.Contains(out, "categories:") {
		t.Error("missing categories")
	}
	// no raw multiline summary
	for _, line := range strings.Split(out, "\n") {
		if strings.Contains(line, "Line1") && strings.Contains(line, "Line2") {
			// collapsed ok
			continue
		}
	}
}

func TestEntryMetaChanged(t *testing.T) {
	a := Entry{Summary: "a", Categories: []string{"x"}}
	b := a
	if entryMetaChanged(a, b) {
		t.Error("identical should not change")
	}
	b.Summary = "b"
	if !entryMetaChanged(a, b) {
		t.Error("summary change")
	}
	b = a
	b.Categories = []string{"y"}
	if !entryMetaChanged(a, b) {
		t.Error("categories change")
	}
}

func TestRefreshPersonalFromGitHubEmpty(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		ConfigDir:    dir,
		SettingsFile: dir + "/catalogs.json",
		DataRoot:     dir,
		PersonalDir:  dir + "/personal",
		PersonalFile: dir + "/personal/catalog.json",
		RemoteRoot:   dir + "/remote",
	}
	if err := SavePersonal(paths, EmptyDocument("personal")); err != nil {
		t.Fatal(err)
	}
	updated, skipped, failed, errs := RefreshPersonalFromGitHub(context.Background(), paths, nil)
	if updated != 0 || failed != 0 {
		t.Errorf("empty catalog: updated=%d failed=%d errs=%v", updated, failed, errs)
	}
	_ = skipped
}

func TestRefreshPersonalSkipsNonGitHub(t *testing.T) {
	dir := t.TempDir()
	paths := Paths{
		ConfigDir: dir, SettingsFile: dir + "/c.json", DataRoot: dir,
		PersonalDir: dir + "/p", PersonalFile: dir + "/p/catalog.json", RemoteRoot: dir + "/r",
	}
	doc := EmptyDocument("personal")
	doc.Apps = []Entry{
		{ID: "local", Executable: "local", Source: Source{Type: "url", URL: "https://example.com/a.AppImage"}},
	}
	if err := SavePersonal(paths, doc); err != nil {
		t.Fatal(err)
	}
	updated, skipped, failed, _ := RefreshPersonalFromGitHub(context.Background(), paths, nil)
	if updated != 0 || skipped != 1 || failed != 0 {
		t.Errorf("got updated=%d skipped=%d failed=%d", updated, skipped, failed)
	}
}
