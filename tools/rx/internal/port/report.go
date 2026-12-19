// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"fmt"
	"io"
	"strings"
)

// RenderCrate writes one line of the table `rx port map` prints: dir, LOC,
// files, class, the three largest counts, route and status, in aligned
// columns. row is nil for a crate the map has no row for. There are no
// terminal colours.
func RenderCrate(w io.Writer, c FCrate, row *Crate) {
	// A dash says that nothing is claimed, where a blank would be read as one.
	route, status := "-", "-"
	if row != nil {
		route, status = dash(string(row.Route)), dash(row.Status)
	}
	counts := top(c.Summary, 3)
	if len(counts) == 0 {
		counts = []string{"-"}
	}
	// The counts column is wide enough for the three longest names at three
	// digits, so that no crate of F pushes its route out of line.
	fmt.Fprintf(w, "%-18s %7d %6d   %s   %-48s %-9s %s\n",
		c.Dir, c.LOC, c.Files, c.Summary.Class, strings.Join(counts, " "), route, status)
}

func dash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}

// RenderGaps prints each gap sentence indented.
func RenderGaps(w io.Writer, gaps []string) {
	for _, gap := range gaps {
		fmt.Fprintln(w, "  "+gap)
	}
}
