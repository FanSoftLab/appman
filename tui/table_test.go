// Package tui provides tests for the table rendering utilities.
package tui

import (
	"bytes"
	"strings"
	"testing"
)

func TestVisibleWidth(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		expected int
	}{
		{"empty string", "", 0},
		{"simple ASCII", "hello", 5},
		{"unicode characters", "hello 世界", 7},               // 5 ASCII + 2 wide chars
		{"ANSI color codes", "\x1b[31mred\x1b[0m", 3},       // "red" without ANSI
		{"ANSI with unicode", "\x1b[32mgreen 世界\x1b[0m", 7}, // "green 世界" without ANSI
		{"only ANSI codes", "\x1b[31m\x1b[0m", 0},
		{"multiple ANSI codes", "\x1b[1m\x1b[31mbold red\x1b[0m", 8},
		{"spaces", "  hello  ", 9},
		{"tabs", "hello\tworld", 11}, // tab counts as 1
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := VisibleWidth(tc.input)
			if result != tc.expected {
				t.Errorf("VisibleWidth(%q) = %d, want %d", tc.input, result, tc.expected)
			}
		})
	}
}

func TestPadRight(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		width    int
		expected string
	}{
		{"simple padding", "hello", 10, "hello     "},
		{"no padding needed", "hello", 5, "hello"},
		{"truncation", "hello", 3, "hello"},
		{"ANSI codes preserved", "\x1b[31mred\x1b[0m", 10, "\x1b[31mred\x1b[0m       "},
		{"empty string", "", 5, "     "},
		{"unicode", "世界", 10, "世界      "}, // 2 wide chars + 6 spaces = 8 visible, but we pad to width
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := PadRight(tc.input, tc.width)
			if result != tc.expected {
				t.Errorf("PadRight(%q, %d) = %q, want %q", tc.input, tc.width, result, tc.expected)
			}
		})
	}
}

func TestPadLeft(t *testing.T) {
	testCases := []struct {
		name     string
		input    string
		width    int
		expected string
	}{
		{"simple padding", "hello", 10, "     hello"},
		{"no padding needed", "hello", 5, "hello"},
		{"truncation", "hello", 3, "hello"},
		{"ANSI codes preserved", "\x1b[31mred\x1b[0m", 10, "       \x1b[31mred\x1b[0m"},
		{"empty string", "", 5, "     "},
		{"unicode", "世界", 10, "      世界"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := PadLeft(tc.input, tc.width)
			if result != tc.expected {
				t.Errorf("PadLeft(%q, %d) = %q, want %q", tc.input, tc.width, result, tc.expected)
			}
		})
	}
}

func TestTableRender(t *testing.T) {
	testCases := []struct {
		name    string
		headers []string
		rows    [][]string
		check   func(*testing.T, string)
	}{
		{
			name:    "basic table",
			headers: []string{"Name", "Version", "Status"},
			rows: [][]string{
				{"app1", "1.0.0", "installed"},
				{"app2", "2.0.0", "available"},
			},
			check: func(t *testing.T, output string) {
				if !strings.Contains(output, "Name") {
					t.Error("Header 'Name' not found")
				}
				if !strings.Contains(output, "app1") {
					t.Error("Row 'app1' not found")
				}
				if !strings.Contains(output, "installed") {
					t.Error("Row 'installed' not found")
				}
				if !strings.Contains(output, "─") {
					t.Error("Separator line not found")
				}
			},
		},
		{
			name:    "empty headers",
			headers: []string{},
			rows:    [][]string{{"a", "b"}},
			check: func(t *testing.T, output string) {
				if output != "" {
					t.Errorf("Expected empty output for empty headers, got %q", output)
				}
			},
		},
		{
			name:    "single column",
			headers: []string{"Name"},
			rows: [][]string{
				{"app1"},
				{"app2"},
			},
			check: func(t *testing.T, output string) {
				if !strings.Contains(output, "app1") {
					t.Error("Row 'app1' not found")
				}
			},
		},
		{
			name:    "rows with fewer columns than headers",
			headers: []string{"A", "B", "C"},
			rows: [][]string{
				{"1", "2"},
			},
			check: func(t *testing.T, output string) {
				if !strings.Contains(output, "1") {
					t.Error("Value '1' not found")
				}
				if !strings.Contains(output, "2") {
					t.Error("Value '2' not found")
				}
			},
		},
		{
			name:    "ANSI codes in cells",
			headers: []string{"Name", "Status"},
			rows: [][]string{
				{"\x1b[31mapp1\x1b[0m", "\x1b[32mok\x1b[0m"},
			},
			check: func(t *testing.T, output string) {
				if !strings.Contains(output, "app1") {
					t.Error("Value 'app1' not found")
				}
				if !strings.Contains(output, "ok") {
					t.Error("Value 'ok' not found")
				}
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			table := &Table{
				headers: tc.headers,
				rows:    tc.rows,
				out:     &buf,
			}
			table.Render()
			output := buf.String()
			tc.check(t, output)
		})
	}
}

func TestTableAddRow(t *testing.T) {
	table := NewTable("A", "B")
	table.AddRow("1", "2")
	table.AddRow("3", "4")

	if len(table.rows) != 2 {
		t.Errorf("Expected 2 rows, got %d", len(table.rows))
	}
	if len(table.rows[0]) != 2 || table.rows[0][0] != "1" || table.rows[0][1] != "2" {
		t.Errorf("First row mismatch: %v", table.rows[0])
	}
	if len(table.rows[1]) != 2 || table.rows[1][0] != "3" || table.rows[1][1] != "4" {
		t.Errorf("Second row mismatch: %v", table.rows[1])
	}
}

func TestTableMinWidths(t *testing.T) {
	// Test that minimum column widths are enforced
	headers := []string{"Short", "A", "B", "LongHeader"}
	rows := [][]string{
		{"x", "y", "z", "w"},
	}

	var buf bytes.Buffer
	table := &Table{
		headers: headers,
		rows:    rows,
		out:     &buf,
	}
	table.Render()
	output := buf.String()

	// Check that minimum widths are respected
	// mins = []int{12, 10, 8, 16}
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) < 3 {
		t.Fatalf("Expected at least 3 lines (header, separator, row), got %d", len(lines))
	}

	// Header line should have columns with at least min widths
	headerLine := lines[0]
	if len(headerLine) < 12+10+8+16+6 { // sum of mins + 3 gaps of 2
		t.Errorf("Header line too short: %d", len(headerLine))
	}
}
