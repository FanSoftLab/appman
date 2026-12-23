package main

import (
	"slices"
	"strings"
	"testing"
)

func TestReorderArgs(t *testing.T) {
	app := buildApp()
	for in, want := range map[string]string{
		"appman remove firefox --yes":                     "appman remove --yes -- firefox",
		"appman install bruno --github --from o/r":        "appman install --github --from o/r -- bruno",
		"appman install --from=x.AppImage foo -q":         "appman install --from=x.AppImage -q -- foo",
		"appman update firefox":                           "appman update -- firefox",
		"appman upgrade --dry-run":                        "appman upgrade --dry-run",
		"appman catalog personal edit foo --summary text": "appman catalog personal edit --summary text -- foo",
		"appman install -- -odd":                          "appman install -- -odd",
		"appman export -":                                 "appman export -- -",
		"appman --version":                                "appman --version",
		"appman catalog":                                  "appman catalog",
		"appman unknown a --b":                            "appman unknown a --b",
		"appman install fire --generate-bash-completion":  "appman install fire --generate-bash-completion",
		"appman": "appman",
	} {
		if got := reorderArgs(app, strings.Fields(in)); !slices.Equal(got, strings.Fields(want)) {
			t.Errorf("%q\n got %q\nwant %q", in, strings.Join(got, " "), want)
		}
	}
}
