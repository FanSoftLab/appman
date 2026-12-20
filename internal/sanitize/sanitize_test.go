package sanitize

import "testing"

func TestString(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"plain", "Krita 5.2", "Krita 5.2"},
		{"unicode", "Привіт 世界 ✓", "Привіт 世界 ✓"},
		{"keeps newline and tab", "a\nb\tc", "a\nb\tc"},
		{"csi color", "\x1b[31mred\x1b[0m", "red"},
		{"clear screen", "x\x1b[2J\x1b[Hy", "xy"},
		{"osc 52 clipboard with BEL", "a\x1b]52;c;cm0gLXJmIH4=\x07b", "ab"},
		{"osc 8 link with ST", "\x1b]8;;https://evil\x1b\\click\x1b]8;;\x1b\\", "click"},
		{"carriage return", "safe\rEVIL", "safeEVIL"},
		{"backspace and bell", "a\bb\x07", "ab"},
		{"c1 csi", "a\u009b2Jb", "ab"},
		{"bidi override", "evil\u202egnp.exe", "evilgnp.exe"},
		{"unterminated escape", "a\x1b", "a"},
		{"unterminated osc", "a\x1b]0;title", "a"},
	}
	for _, c := range cases {
		if got := String(c.in); got != c.want {
			t.Errorf("%s: String(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestStruct(t *testing.T) {
	type inner struct{ URL string }
	type entry struct {
		Name       string
		Categories []string
		Links      []inner
		Ptr        *inner
		Meta       map[string]string
		hidden     string
	}
	e := entry{
		Name:       "app\x1b[2J",
		Categories: []string{"a\x1b[1mb"},
		Links:      []inner{{URL: "https://x\x07"}},
		Ptr:        &inner{URL: "\x1b]52;c;x\x07u"},
		Meta:       map[string]string{"k\r": "v\x1b[0m"},
		hidden:     "\x1b",
	}
	Struct(&e)
	if e.Name != "app" || e.Categories[0] != "ab" || e.Links[0].URL != "https://x" || e.Ptr.URL != "u" {
		t.Errorf("not cleaned: %+v %+v", e, *e.Ptr)
	}
	if v, ok := e.Meta["k"]; !ok || v != "v" {
		t.Errorf("map not cleaned: %q", e.Meta)
	}
	if e.hidden != "\x1b" {
		t.Error("unexported field must stay untouched")
	}
	Struct(nil)
	Struct(e) // not a pointer: no panic
}
