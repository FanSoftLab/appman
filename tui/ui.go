package tui

import (
	"fmt"
	"os"
	"strings"

	"github.com/fatih/color"
	"github.com/mattn/go-runewidth"
	"golang.org/x/term"
)

var (
	Cyan = color.New(color.FgCyan).SprintFunc()
	Bold = color.New(color.Bold).SprintFunc()
	Dim  = color.New(color.Faint).SprintFunc()

	headerStyle = color.New(color.Faint, color.Bold).SprintFunc()
)

// Rule widths are clamped so wide terminals do not get endless lines.
const (
	minRuleWidth = 40
	maxRuleWidth = 80
)

// TermWidth returns the stdout terminal width, or 80 when stdout is not a terminal.
func TermWidth() int {
	w, _, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil || w <= 0 {
		return 80
	}
	return w
}

// RuleWidth is the width of section rules: terminal width minus the indent, clamped.
func RuleWidth() int {
	w := TermWidth() - 2
	if w < minRuleWidth {
		return minRuleWidth
	}
	if w > maxRuleWidth {
		return maxRuleWidth
	}
	return w
}

// Rule prints an indented dim horizontal line.
func Rule() {
	fmt.Println("  " + Dim(strings.Repeat("─", RuleWidth()-2)))
}

// Section prints "◆ Title  meta" with a blank line above and below.
// meta is optional secondary text (counts, filters).
func Section(title, meta string) {
	line := "\n" + Cyan("◆") + " " + Bold(title)
	if meta != "" {
		line += "  " + Dim(meta)
	}
	fmt.Println(line)
	fmt.Println()
}

// Summary prints the final status line of a command: an icon and text.
func Summary(icon, text string) {
	fmt.Printf("\n%s %s\n", icon, text)
}

// Hint prints a dim label with a highlighted command, indented under a summary.
func Hint(label, cmd string) {
	fmt.Printf("  %s %s\n", Dim(PadRight(label, 9)), Cyan(cmd))
}

// Header formats a table header cell.
func Header(s string) string {
	return headerStyle(StripANSI(s))
}

// Count formats "n word" with the number in bold and a simple English plural.
func Count(n int, word string) string {
	if n != 1 {
		if strings.HasSuffix(word, "ch") || strings.HasSuffix(word, "s") || strings.HasSuffix(word, "x") {
			word += "es"
		} else {
			word += "s"
		}
	}
	return fmt.Sprintf("%s %s", Bold(fmt.Sprint(n)), word)
}

// DisableColor turns off all color output for the rest of the process.
func DisableColor() {
	color.NoColor = true
}

var selectedStyle = color.New(color.ReverseVideo).SprintFunc()

// Selected highlights the cursor row of an interactive list.
// Inner color codes are removed so the highlight is one solid bar.
func Selected(s string) string {
	return selectedStyle(StripANSI(s))
}

// Failed formats a failure count for summaries: dim at zero, red otherwise.
func Failed(n int) string {
	if n == 0 {
		return Dim("0 failed")
	}
	return Red(fmt.Sprintf("%d failed", n))
}

// Wrap splits text into lines of at most width cells, breaking between words.
// A word longer than a line is cut. Width must be at least 2.
func Wrap(text string, width int) []string {
	if width < 2 {
		width = 2
	}
	var out []string
	line := ""
	for _, word := range strings.Fields(text) {
		for VisibleWidth(word) > width {
			if line != "" {
				out = append(out, line)
				line = ""
			}
			cut := runewidth.Truncate(word, width, "")
			out = append(out, cut)
			word = strings.TrimPrefix(word, cut)
		}
		switch {
		case line == "":
			line = word
		case VisibleWidth(line)+1+VisibleWidth(word) <= width:
			line += " " + word
		default:
			out = append(out, line)
			line = word
		}
	}
	if line != "" {
		out = append(out, line)
	}
	return out
}
