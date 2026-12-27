package main

import (
	"fmt"
	"strings"
)

// writeSectionHeader writes a titled section header: the title, an
// underline of box-drawing dashes matching its length, and a blank line.
func writeSectionHeader(b *strings.Builder, title string) {
	b.WriteString(title + "\n")
	b.WriteString(strings.Repeat("─", len(title)) + "\n")
	b.WriteString("\n")
}

// renderTable writes an aligned table with box-drawing separators.
// All columns except the last are left-padded to auto-computed widths.
// The last column is unpadded. Terminated by a blank line.
func renderTable(b *strings.Builder, headers []string, rows [][]string) {
	widths := columnWidths(headers, rows)

	writeTableRow(b, widths, headers)
	writeTableSeparator(b, widths)
	for _, row := range rows {
		writeTableRow(b, widths, row)
	}

	b.WriteString("\n\n")
}

// columnWidths computes the max width for each column except the last from
// the header and row content. The last column width is the header length only.
func columnWidths(headers []string, rows [][]string) []int {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
	}
	for _, row := range rows {
		for i := 0; i+1 < len(headers) && i < len(row); i++ {
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
	}
	return widths
}

// writeTableRow writes one row of an aligned table. All columns except the
// last are left-padded to widths[i].
func writeTableRow(b *strings.Builder, widths []int, cells []string) {
	b.WriteString("  ")
	for i, cell := range cells {
		if i > 0 {
			b.WriteString("  ")
		}
		if i+1 < len(widths) {
			fmt.Fprintf(b, "%-*s", widths[i], cell)
		} else {
			b.WriteString(cell)
		}
	}
	b.WriteString("\n")
}

// writeTableSeparator writes a dashed separator row matching column widths.
func writeTableSeparator(b *strings.Builder, widths []int) {
	sep := make([]string, len(widths))
	for i := range widths {
		sep[i] = strings.Repeat("─", widths[i])
	}
	writeTableRow(b, widths, sep)
}
