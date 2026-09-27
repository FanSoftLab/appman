package tui

import (
	"fmt"
	"io"
	"os"
	"strings"
)

// Table prints aligned columns, measuring width without ANSI color codes.
type Table struct {
	headers []string
	rows    [][]string
	out     io.Writer
}

// NewTable creates a table that writes to stdout.
func NewTable(headers ...string) *Table {
	return &Table{headers: headers, out: os.Stdout}
}

// AddRow appends a row; cell count should match headers.
func (t *Table) AddRow(cols ...string) {
	t.rows = append(t.rows, cols)
}

// Render prints the header, separator, and all rows with aligned columns.
func (t *Table) Render() {
	cols := len(t.headers)
	if cols == 0 {
		return
	}

	// Max visible width per column (header + rows)
	widths := make([]int, cols)
	for i, h := range t.headers {
		widths[i] = VisibleWidth(h)
	}
	for _, row := range t.rows {
		for i := 0; i < cols && i < len(row); i++ {
			if w := VisibleWidth(row[i]); w > widths[i] {
				widths[i] = w
			}
		}
	}

	// Minimum readable widths
	mins := []int{12, 10, 8, 16}
	for i := 0; i < cols && i < len(mins); i++ {
		if widths[i] < mins[i] {
			widths[i] = mins[i]
		}
	}

	writeRow := func(cells []string) {
		parts := make([]string, 0, cols)
		for i := 0; i < cols; i++ {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			// Last column: no trailing pad
			if i == cols-1 {
				parts = append(parts, cell)
			} else {
				parts = append(parts, PadRight(cell, widths[i]))
			}
		}
		fmt.Fprintln(t.out, strings.Join(parts, "  "))
	}

	writeRow(t.headers)

	// Separator spans total width
	total := 0
	for i, w := range widths {
		total += w
		if i < cols-1 {
			total += 2 // gap
		}
	}
	if total < 60 {
		total = 60
	}
	fmt.Fprintln(t.out, strings.Repeat("─", total))

	for _, row := range t.rows {
		writeRow(row)
	}
}
