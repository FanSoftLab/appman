package logging

import (
	"bytes"
	"strings"
	"testing"
)

func TestLoggerLevels(t *testing.T) {
	for _, debug := range []bool{false, true} {
		var buf bytes.Buffer
		l := New(&buf, debug)
		l.Debug("a", 1)
		l.Debugf("b=%d", 2)
		l.Infof("c=%d", 3)
		l.Warn("d", 4)
		l.Warnf("e=%d", 5)
		l.Errorf("f=%d", 6)

		want := []string{"INFO  c=3", "WARN  d 4", "WARN  e=5", "ERROR f=6"}
		if debug {
			want = append([]string{"DEBUG a 1", "DEBUG b=2"}, want...)
		}
		lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
		if len(lines) != len(want) {
			t.Fatalf("debug=%v: got %d lines, want %d:\n%s", debug, len(lines), len(want), buf.String())
		}
		for i := range want {
			if !strings.HasSuffix(lines[i], want[i]) {
				t.Errorf("line %q, want suffix %q", lines[i], want[i])
			}
		}
	}
}
