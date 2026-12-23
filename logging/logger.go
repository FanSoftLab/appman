package logging

import (
	"fmt"
	"io"
	"log"
)

// Logger writes leveled messages. It is safe for concurrent use.
type Logger struct {
	out   *log.Logger
	debug bool
}

// New returns a logger that writes to w. Debug messages are dropped unless
// debug is true.
func New(w io.Writer, debug bool) *Logger {
	return &Logger{out: log.New(w, "", log.LstdFlags), debug: debug}
}

func (l *Logger) write(level, msg string) {
	l.out.Print(level + " " + msg)
}

// Debug logs its arguments in the style of fmt.Sprintln.
func (l *Logger) Debug(v ...any) {
	if l.debug {
		l.write("DEBUG", fmt.Sprintln(v...))
	}
}

// Debugf logs a formatted message.
func (l *Logger) Debugf(format string, v ...any) {
	if l.debug {
		l.write("DEBUG", fmt.Sprintf(format, v...))
	}
}

// Infof logs a formatted message.
func (l *Logger) Infof(format string, v ...any) { l.write("INFO ", fmt.Sprintf(format, v...)) }

// Warn logs its arguments in the style of fmt.Sprintln.
func (l *Logger) Warn(v ...any) { l.write("WARN ", fmt.Sprintln(v...)) }

// Warnf logs a formatted message.
func (l *Logger) Warnf(format string, v ...any) { l.write("WARN ", fmt.Sprintf(format, v...)) }

// Errorf logs a formatted message.
func (l *Logger) Errorf(format string, v ...any) { l.write("ERROR", fmt.Sprintf(format, v...)) }
