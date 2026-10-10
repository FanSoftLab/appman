package helpers

import "testing"

func TestFormatDisplayTime(t *testing.T) {
	cases := map[string]string{
		"2026-09-27 18:28:37.078468012 +0300 EEST m=+6.236951349": "2026-09-27 18:28",
		"2026-09-22":                "2026-09-22 00:00",
		"2026-09-27T18:28:37+03:00": "2026-09-27 18:28",
		"":                          "—",
	}
	for in, wantPrefix := range cases {
		got := FormatDisplayTime(in)
		if in == "" {
			if got != "—" {
				t.Fatalf("empty: got %q", got)
			}
			continue
		}
		if len(got) < 16 {
			t.Fatalf("%q -> %q (too short)", in, got)
		}
		// date part must match
		if got[:10] != wantPrefix[:10] {
			t.Fatalf("%q -> %q want date %s", in, got, wantPrefix[:10])
		}
		t.Logf("%q -> %q", in, got)
	}
}
