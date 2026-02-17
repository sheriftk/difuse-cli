package ui

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"
)

func RenderTable(headers []string, data [][]string) {
	// minwidth 0, tabwidth 8, padding 4, padchar space, flags 0
	w := tabwriter.NewWriter(os.Stdout, 0, 8, 4, ' ', 0)

	// 1. Headers
	for _, h := range headers {
		fmt.Fprintf(w, "%s\t", strings.ToUpper(h))
	}
	fmt.Fprintln(w)

	// 2. Underline
	for i := 0; i < len(headers); i++ {
		fmt.Fprint(w, "----------\t")
	}
	fmt.Fprintln(w)

	// 3. Multi-line Rows
	for _, row := range data {
		maxLines := 0
		colLines := make([][]string, len(row))

		for i, cell := range row {
			lines := strings.Split(cell, "\n")
			colLines[i] = lines
			if len(lines) > maxLines {
				maxLines = len(lines)
			}
		}

		for l := 0; l < maxLines; l++ {
			for c := 0; c < len(row); c++ {
				lineText := ""
				if l < len(colLines[c]) {
					lineText = colLines[c][l]
				}
				fmt.Fprintf(w, "%s\t", lineText)
			}
			fmt.Fprintln(w)
		}
	}
	w.Flush()
	fmt.Println()
}
