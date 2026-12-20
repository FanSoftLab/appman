// Package sanitize removes terminal control sequences from untrusted text.
//
// Catalog entries, GitHub release data and server error messages are printed
// to the terminal. Without cleaning, a remote catalog could embed escape
// sequences that rewrite the screen, change the clipboard (OSC 52) or hide a
// link target (OSC 8).
package sanitize

import (
	"reflect"
	"strings"
)

// String returns s without escape sequences, control characters (except
// newline and tab) and bidirectional override characters.
func String(s string) string {
	if isClean(s) {
		return s
	}
	var b strings.Builder
	b.Grow(len(s))
	rs := []rune(s)
	for i := 0; i < len(rs); i++ {
		r := rs[i]
		switch {
		case r == 0x1b:
			i = skipEscape(rs, i)
		case r == 0x9b: // C1 CSI
			i = skipCSI(rs, i+1)
		case r == 0x9d: // C1 OSC
			i = skipString(rs, i+1)
		case r == '\n' || r == '\t':
			b.WriteRune(r)
		case r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f):
			// other control characters, including CR
		case isBidiControl(r):
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Struct cleans every string reachable from v in place: fields, slices,
// arrays, maps and pointers. v must be a pointer.
func Struct(v any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.IsNil() {
		return
	}
	walk(rv.Elem())
}

func walk(v reflect.Value) {
	switch v.Kind() {
	case reflect.String:
		if v.CanSet() {
			if s := v.String(); !isClean(s) {
				v.SetString(String(s))
			}
		}
	case reflect.Pointer, reflect.Interface:
		if !v.IsNil() {
			walk(v.Elem())
		}
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			if v.Type().Field(i).IsExported() {
				walk(v.Field(i))
			}
		}
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			walk(v.Index(i))
		}
	case reflect.Map:
		if v.Len() == 0 {
			return
		}
		// Map values are not addressable: rebuild entries with cleaned keys and values.
		type kv struct{ k, val reflect.Value }
		var entries []kv
		iter := v.MapRange()
		for iter.Next() {
			k := reflect.New(iter.Key().Type()).Elem()
			k.Set(iter.Key())
			val := reflect.New(iter.Value().Type()).Elem()
			val.Set(iter.Value())
			walk(k)
			walk(val)
			entries = append(entries, kv{k, val})
		}
		if !v.CanInterface() {
			return
		}
		for _, e := range entries {
			v.SetMapIndex(e.k, reflect.Value{})
		}
		for _, e := range entries {
			v.SetMapIndex(e.k, e.val)
		}
	}
}

// isClean reports whether s needs no changes (the common case, no allocation).
func isClean(s string) bool {
	for _, r := range s {
		if (r < 0x20 && r != '\n' && r != '\t') || (r >= 0x7f && r <= 0x9f) || isBidiControl(r) {
			return false
		}
	}
	return true
}

func isBidiControl(r rune) bool {
	return (r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) || r == 0x200e || r == 0x200f || r == 0x061c
}

// skipEscape returns the index of the last rune of the escape sequence that starts at i.
func skipEscape(rs []rune, i int) int {
	if i+1 >= len(rs) {
		return i
	}
	switch rs[i+1] {
	case '[':
		return skipCSI(rs, i+2)
	case ']', 'P', 'X', '^', '_': // OSC, DCS, SOS, PM, APC: run until BEL or ST
		return skipString(rs, i+2)
	default:
		return i + 1 // two-character escape
	}
}

// skipCSI returns the index of the final byte of a CSI sequence whose parameters start at i.
func skipCSI(rs []rune, i int) int {
	for ; i < len(rs); i++ {
		if rs[i] >= 0x40 && rs[i] <= 0x7e {
			return i
		}
	}
	return len(rs) - 1
}

// skipString returns the index of the terminator (BEL or ESC \) of a control string starting at i.
func skipString(rs []rune, i int) int {
	for ; i < len(rs); i++ {
		if rs[i] == 0x07 || rs[i] == 0x9c {
			return i
		}
		if rs[i] == 0x1b && i+1 < len(rs) && rs[i+1] == '\\' {
			return i + 1
		}
	}
	return len(rs) - 1
}
