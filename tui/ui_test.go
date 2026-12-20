package tui

import (
	"reflect"
	"testing"

	"github.com/fatih/color"
)

func TestWrap(t *testing.T) {
	cases := []struct {
		in    string
		width int
		want  []string
	}{
		{"", 10, nil},
		{"one two three", 7, []string{"one two", "three"}},
		{"  spaced   out  ", 20, []string{"spaced out"}},
		{"abcdefghij", 4, []string{"abcd", "efgh", "ij"}},
		{"a 世界世界", 4, []string{"a", "世界", "世界"}},
	}
	for _, c := range cases {
		if got := Wrap(c.in, c.width); !reflect.DeepEqual(got, c.want) {
			t.Errorf("Wrap(%q, %d) = %q, want %q", c.in, c.width, got, c.want)
		}
	}
}

func TestCount(t *testing.T) {
	prev := color.NoColor
	DisableColor()
	t.Cleanup(func() { color.NoColor = prev })
	for _, c := range []struct {
		n          int
		word, want string
	}{{1, "app", "1 app"}, {2, "app", "2 apps"}, {0, "match", "0 matches"}} {
		if got := Count(c.n, c.word); got != c.want {
			t.Errorf("Count(%d, %q) = %q, want %q", c.n, c.word, got, c.want)
		}
	}
}
