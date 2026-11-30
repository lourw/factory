package tui

import (
	"io"
	"strings"
)

// Table renders rows as aligned columns.
type Table struct {
	Indent   string // prefix for every row
	Gap      int    // spaces between columns; 0 means 2
	MaxWidth int    // 0 means unlimited; else the last cell is truncated to fit
	rows     [][]string
}

// Row appends a row of cells.
func (t *Table) Row(cells ...string) {
	t.rows = append(t.rows, cells)
}

// Render writes the table to w.
func (t *Table) Render(w io.Writer) {
	io.WriteString(w, t.String())
}

// String returns the rendered table, one line per row.
func (t *Table) String() string {
	gap := t.Gap
	if gap == 0 {
		gap = 2
	}
	var widths []int
	for _, row := range t.rows {
		for i, c := range row {
			if i >= len(widths) {
				widths = append(widths, 0)
			}
			widths[i] = max(widths[i], Width(c))
		}
	}
	spaces := strings.Repeat(" ", gap)
	var b strings.Builder
	for _, row := range t.rows {
		line := t.Indent
		if len(row) > 0 {
			for i, c := range row[:len(row)-1] {
				line += Pad(c, widths[i]) + spaces
			}
			last := row[len(row)-1]
			if t.MaxWidth > 0 {
				last = Truncate(last, t.MaxWidth-Width(line))
			}
			line += last
		}
		b.WriteString(strings.TrimRight(line, " "))
		b.WriteString("\n")
	}
	return b.String()
}
