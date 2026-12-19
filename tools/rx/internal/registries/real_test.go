// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fCheckout is where F is on this machine. F's files are what these parsers
// follow, so each is run against the real ones. Where F is not checked out —
// a clean CI workspace, for one — the tests are skipped: testdata holds
// byte-for-byte copies of what the others need.
const fCheckout = "/home/dimmus/f"

// fRead reads one file of F, and skips the test when it is not there.
func fRead(t *testing.T, rel string) []byte {
	t.Helper()
	src, err := os.ReadFile(filepath.Join(fCheckout, rel))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("%s/%s is not checked out", fCheckout, rel)
	}
	if err != nil {
		t.Fatalf("reading %s/%s: %v", fCheckout, rel, err)
	}
	return src
}

// fEntries returns the names in a directory of F, sorted, and skips the test
// when the directory is not there.
func fEntries(t *testing.T, rel string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(fCheckout, rel))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skipf("%s/%s is not checked out", fCheckout, rel)
	}
	if err != nil {
		t.Fatalf("reading %s/%s: %v", fCheckout, rel, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	slices.Sort(names)
	return names
}

// TestRealFTODO reads the file these rules were taken from. It is the one
// check that the grammar here covers every line of a list 2,700 lines long,
// which no fixture of a dozen lines can show.
func TestRealFTODO(t *testing.T) {
	tasks, err := ParseTODO(fRead(t, "TODO.md"))
	if err != nil {
		t.Fatalf("F's TODO.md does not parse: %v", err)
	}
	if len(tasks) < 270 {
		t.Fatalf("F's TODO.md yielded %d tasks, where it has at least 270", len(tasks))
	}
	seen := make(map[string]bool, len(tasks))
	oneExit := 0
	for _, task := range tasks {
		if seen[task.ID] {
			t.Fatalf("task %s is on two lines", task.ID)
		}
		seen[task.ID] = true
		if task.Exits == 1 {
			oneExit++
		}
	}
	if oneExit < 260 {
		t.Fatalf("%d of %d tasks carry exactly one exit line, where at least 260 do", oneExit, len(tasks))
	}
}

func TestRealFRFCs(t *testing.T) {
	var numbers []string
	for _, name := range fEntries(t, "docs/rfc") {
		rel := "docs/rfc/" + name
		text := fRead(t, rel)
		r, err := ParseRFC(rel, text)
		if _, _, entry := splitName(rel, ".md"); !entry {
			if err == nil {
				t.Errorf("%s is not an entry, and ParseRFC read it as %+v", rel, r)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		if r.Title == "" || r.Status == "" {
			t.Errorf("%s reads as title %q and status %q", rel, r.Title, r.Status)
		}
		numbers = append(numbers, r.Number)
	}
	if len(numbers) < 50 {
		t.Fatalf("%d RFCs were read from F, where it has at least 50", len(numbers))
	}
	slices.Sort(numbers)
	for i := 1; i < len(numbers); i++ {
		if numbers[i] == numbers[i-1] {
			t.Fatalf("two RFCs in F are filed under %s", numbers[i])
		}
	}
}

func TestRealFIntents(t *testing.T) {
	count := 0
	for _, name := range fEntries(t, "intent") {
		dir := "intent/" + name
		number, _, entry := splitName(dir, "")
		if !entry {
			continue
		}
		files := make(map[string][]byte)
		for _, file := range fEntries(t, dir) {
			files[file] = fRead(t, dir+"/"+file)
		}
		in, err := ParseIntent(dir, files)
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		if in.ID != number || in.Status == "" || in.Title == "" {
			t.Errorf("%s reads as %+v", dir, in)
		}
		count++
	}
	if count < 10 {
		t.Fatalf("%d intents were read from F, where it has at least 10", count)
	}
}

func TestRealFClaims(t *testing.T) {
	var numbers []string
	for _, name := range fEntries(t, "claims") {
		if !strings.HasSuffix(name, ".toml") {
			continue
		}
		rel := "claims/" + name
		c, err := ParseClaim(rel, fRead(t, rel))
		if err != nil {
			t.Errorf("%v", err)
			continue
		}
		if c.Statement == "" || c.Metrics.Primary == "" {
			t.Errorf("%s reads as statement %q and primary %q", rel, c.Statement, c.Metrics.Primary)
		}
		// The one claim whose bounds are multiples of another metric, which
		// is the shape a table of floats alone cannot read.
		if name == "0013-deadline-overtake-latency.toml" {
			ordered, arrival := c.Threshold["ns_hard_read_wait_ordered_p99"], c.Threshold["ns_hard_read_wait_arrival_p99"]
			if ordered["value"] != 2 || arrival["value"] != 5 {
				t.Errorf("%s reads its two relative bounds as %v and %v", rel, ordered, arrival)
			}
			if c.RelativeTo["ns_hard_read_wait_ordered_p99"]["max_multiple_of"] != "ns_uncontended_read" ||
				c.RelativeTo["ns_hard_read_wait_arrival_p99"]["min_multiple_of"] != "ns_uncontended_read" {
				t.Errorf("%s reads its relative bounds as %v", rel, c.RelativeTo)
			}
		}
		numbers = append(numbers, c.Number)
	}
	if len(numbers) < 30 {
		t.Fatalf("%d claims were read from F, where it has at least 30", len(numbers))
	}
	slices.Sort(numbers)
	for i := 1; i < len(numbers); i++ {
		if numbers[i] == numbers[i-1] {
			t.Fatalf("two claims in F are filed under %s", numbers[i])
		}
	}
}
