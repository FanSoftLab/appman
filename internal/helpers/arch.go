// Package helpers provides shared utility functions used across the appman application.
// It includes interactive survey prompts, file operations, network checks,
// architecture filtering, and asset management utilities.
//
// This package is internal and not intended for external use.
package helpers

import (
	"runtime"
	"slices"
	"strings"
	"unicode"
)

// ARCH maps Go architecture identifiers to their common alternative names.
// Used for filtering AppImage releases by compatible architecture.
var ARCH = map[string][]string{
	"amd64": {"x86_64", "amd64", "x64"},
	"386":   {"i386", "i686", "x86"},
	"arm":   {"armhf", "armv7", "arm"},
	"arm64": {"aarch64", "arm64"},
}

// HasArch reports whether a file name names the current GOARCH, such as
// "app-x86_64.AppImage". Letter case is ignored.
func HasArch(name string) bool {
	return slices.Contains(archsIn(name), runtime.GOARCH)
}

// IsForeignArch reports whether a file name names only architectures that this
// computer cannot run. A name without an architecture is not foreign:
// electron-builder publishes "App-1.0.AppImage" for x86_64 next to
// "App-1.0-arm64.AppImage".
func IsForeignArch(name string) bool {
	archs := archsIn(name)
	return len(archs) > 0 && !slices.ContainsFunc(archs, runsOn)
}

// runsOn reports whether programs for arch can run on the current GOARCH.
// 64-bit x86 and ARM systems can also run 32-bit programs.
func runsOn(arch string) bool {
	switch runtime.GOARCH {
	case "amd64":
		return arch == "amd64" || arch == "386"
	case "arm64":
		return arch == "arm64" || arch == "arm"
	}
	return arch == runtime.GOARCH
}

// archMarks are safe to find anywhere in a name. The order matters: a found
// mark is removed, so "x86_64" does not count as "x86" too.
var archMarks = []struct{ mark, arch string }{
	{"x86_64", "amd64"}, {"x86-64", "amd64"}, {"amd64", "amd64"},
	{"aarch64", "arm64"}, {"arm64", "arm64"}, {"armv8", "arm64"},
	{"armhf", "arm"}, {"armv7", "arm"}, {"armv6", "arm"},
	{"i386", "386"}, {"i686", "386"}, {"ia32", "386"},
	{"riscv64", "riscv64"}, {"ppc64le", "ppc64le"}, {"s390x", "s390x"},
	{"loongarch64", "loong64"}, {"loong64", "loong64"},
}

// archWords are short, so they count only as a separate word: "charm" is not
// an ARM build.
var archWords = map[string]string{"x64": "amd64", "x86": "386", "arm": "arm"}

// archsIn returns the GOARCH values that a file name mentions.
func archsIn(name string) []string {
	rest := strings.ToLower(name)
	var out []string
	for _, m := range archMarks {
		if strings.Contains(rest, m.mark) {
			out = append(out, m.arch)
			rest = strings.ReplaceAll(rest, m.mark, " ")
		}
	}
	for _, word := range strings.FieldsFunc(rest, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if arch, ok := archWords[word]; ok {
			out = append(out, arch)
		}
	}
	return out
}
