// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"bytes"
	"strings"
	"testing"
)

func TestRenderCrate(t *testing.T) {
	hits := []Hit{
		{ConstructUnsafe, 1}, {ConstructUnsafe, 2}, {ConstructUnsafe, 3},
		{ConstructVolatile, 1}, {ConstructVolatile, 2},
		{ConstructAsm, 1},
		{ConstructCoreArch, 1},
	}
	c := FCrate{Dir: "abi", LOC: 30713, Files: 23, Summary: Summarize(hits, 30713)}
	row := &Crate{F: "abi", Rex: []string{"rx_abi"}, Route: RouteEntry, Status: "skeleton"}

	var b bytes.Buffer
	RenderCrate(&b, c, row)
	line := b.String()
	// The three largest counts; `core::arch` is the fourth and stays off.
	for _, want := range []string{"abi", "30713", "23", "C", "unsafe=3", "volatile=2", "asm!=1", "entry", "skeleton"} {
		if !strings.Contains(line, want) {
			t.Errorf("line %q does not say %q", line, want)
		}
	}
	if strings.Contains(line, "core::arch") {
		t.Errorf("line %q prints a fourth construct", line)
	}
	if !strings.HasSuffix(line, "\n") || strings.Contains(strings.TrimSuffix(line, "\n"), "\n") {
		t.Errorf("a crate is one line ending in a newline, got %q", line)
	}
	if line != strings.TrimRight(line, " \n")+"\n" {
		t.Errorf("line %q ends in blanks", line)
	}

	// A crate with no row still gets its line, and claims no route or status.
	b.Reset()
	RenderCrate(&b, c, nil)
	got := b.String()
	fields := strings.Fields(got)
	if !strings.Contains(got, "abi") || !strings.Contains(got, "C") {
		t.Errorf("a crate with no row prints %q", got)
	}
	if n := len(fields); n < 2 || fields[n-1] != "-" || fields[n-2] != "-" {
		t.Errorf("a crate with no row prints route and status as %q, want - and -", fields[n-2:])
	}
	for _, route := range []string{"dialect", "rattle", "entry", "host", "replaced", "deferred"} {
		if strings.Contains(got, route) {
			t.Errorf("a crate with no row claims the route %q: %q", route, got)
		}
	}
}

func TestRenderCrateEmpty(t *testing.T) {
	c := FCrate{Dir: "env", Summary: Summarize(nil, 1955)}
	var b bytes.Buffer
	RenderCrate(&b, c, &Crate{Route: RouteDialect})
	got := b.String()
	// Nothing found is said as a dash rather than left out.
	for _, want := range []string{"env", "0", "A", " - ", "dialect"} {
		if !strings.Contains(got, want) {
			t.Errorf("line %q does not say %q", got, want)
		}
	}
	if got != strings.TrimRight(got, " \n")+"\n" {
		t.Errorf("line %q ends in blanks", got)
	}
}

func TestRenderGaps(t *testing.T) {
	var b bytes.Buffer
	RenderGaps(&b, []string{"first gap.", "second gap."})
	want := "  first gap.\n  second gap.\n"
	if got := b.String(); got != want {
		t.Errorf("RenderGaps printed %q, want %q", got, want)
	}
	b.Reset()
	RenderGaps(&b, nil)
	if b.Len() != 0 {
		t.Errorf("RenderGaps printed %q for no gaps, want nothing", b.String())
	}
}
