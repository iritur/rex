// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// todoLines is a TODO.md with every shape the parser reads: the four marks,
// the four sizes and no size, the three fields and a label that is not one,
// a block ended by a blockquote, by a rule and by a heading.
var todoLines = []string{
	"# TODO",
	"",
	"## How this list works",
	"",
	"**Status:** `[ ]` todo · `[x]` done · `[>]` in progress.",
	"",
	"---",
	"",
	"## E0 — Ground truth",
	"",
	"*Phase 00, milestones M0–M6. The system boots.*",
	"",
	"### Decide",
	"",
	"- [x] **E0-D01** `S` Write RFC 0009 — three clocks, and only one of them orders anything.",
	"  Monotonic `Instant` is the sole ordering clock; wall time is an injectable datum.",
	"  *exit:* RFC merged; `abi` documents `Sqe.deadline`.",
	"  *needs:* E0-B02, E0-B03 (the doorbell), E0-B02",
	"",
	"  **R03 is a marker.** A paragraph of prose after a blank line.",
	"  *exit, rewritten:* not a field: the label is not one of the three.",
	"- [ ] **E0-R04** `XL` **Release 0.1.** Two gating claims, one tag.",
	"  Some prose continuing the task.",
	"  *exit:* the tag exists, the package is attached.",
	"  *needs:* — (`docs/what-must-be-stated.html` section 20 schedules it M1–M2)",
	"",
	"> ### Gate G0",
	"> A competent skeptic tries to refute a published claim.",
	"  This indented line is outside every block.",
	"",
	"---",
	"",
	"## E2 — State",
	"",
	"- [~] **E2-B07** `M` A dropped or owed task.",
	"  *exit:* nothing; `E2-B07a` does it instead.",
	"- [>] **E2-P16** RustMC on the cursor protocol: no size here.",
	"  *exit:* **not met.** It cannot be met under the current toolchain pin.",
	"  **And running it settled the question.** Prose that follows the exit.",
	"  *needs:* E2-B07, rather than the whole of `E2-B00`, and E1-B05",
	"",
	"## Always on",
	"",
	"- [ ] **A-01** `docs/TESTING-STATUS.md` reflects reality. It is the page.",
	"  *mechanism:* `rx unsafe`, and `--by-file` for the reason it moved.",
	"  *cadence:* every release, and every time a layer changes status.",
	"- [ ] **A-02** Every reversal gets an RFC.",
	"  *cadence:* every decision that changes something already written down.",
	"  *cadence:* weekly",
	"- [x] **X7-06** `L` **Release 1.0.**",
	"\t*exit:* gate G7.",
}

// line is the 1-based number of the first line of the fixture that holds
// mark, so that an expectation names what it is looking at and not a number
// that moves when the fixture grows.
func line(t *testing.T, mark string) int {
	t.Helper()
	if i := slices.IndexFunc(todoLines, func(l string) bool { return strings.Contains(l, mark) }); i >= 0 {
		return i + 1
	}
	t.Fatalf("no line of the fixture holds %q", mark)
	return 0
}

func todoWant(t *testing.T) []Task {
	return []Task{
		{
			ID: "E0-D01", Mark: "x", Size: "S",
			Title:    "Write RFC 0009 — three clocks, and only one of them orders anything.",
			Line:     line(t, "**E0-D01**"),
			Section:  "E0 — Ground truth",
			Exit:     "RFC merged; `abi` documents `Sqe.deadline`.",
			Exits:    1,
			ExitLine: line(t, "Sqe.deadline"),
			Needs:    []string{"E0-B02", "E0-B03"},
			Body: []string{
				"Monotonic `Instant` is the sole ordering clock; wall time is an injectable datum.",
				"**R03 is a marker.** A paragraph of prose after a blank line.",
				"*exit, rewritten:* not a field: the label is not one of the three.",
			},
		},
		{
			ID: "E0-R04", Mark: " ", Size: "XL",
			Title:    "**Release 0.1.** Two gating claims, one tag.",
			Line:     line(t, "**E0-R04**"),
			Section:  "E0 — Ground truth",
			Exit:     "the tag exists, the package is attached.",
			Exits:    1,
			ExitLine: line(t, "the package is attached"),
			Body:     []string{"Some prose continuing the task."},
		},
		{
			ID: "E2-B07", Mark: "~", Size: "M",
			Title:    "A dropped or owed task.",
			Line:     line(t, "**E2-B07**"),
			Section:  "E2 — State",
			Exit:     "nothing; `E2-B07a` does it instead.",
			Exits:    1,
			ExitLine: line(t, "E2-B07a"),
		},
		{
			ID: "E2-P16", Mark: ">", Size: "",
			Title:    "RustMC on the cursor protocol: no size here.",
			Line:     line(t, "**E2-P16**"),
			Section:  "E2 — State",
			Exit:     "**not met.** It cannot be met under the current toolchain pin.",
			Exits:    1,
			ExitLine: line(t, "cannot be met under"),
			Needs:    []string{"E2-B07", "E1-B05"},
			Body:     []string{"**And running it settled the question.** Prose that follows the exit."},
		},
		{
			ID: "A-01", Mark: " ", Size: "",
			Title:   "`docs/TESTING-STATUS.md` reflects reality. It is the page.",
			Line:    line(t, "**A-01**"),
			Section: "Always on",
			Cadence: "every release, and every time a layer changes status.",
			Body:    []string{"*mechanism:* `rx unsafe`, and `--by-file` for the reason it moved."},
		},
		{
			ID: "A-02", Mark: " ", Size: "",
			Title:   "Every reversal gets an RFC.",
			Line:    line(t, "**A-02**"),
			Section: "Always on",
			Cadence: "every decision that changes something already written down.\nweekly",
		},
		{
			ID: "X7-06", Mark: "x", Size: "L",
			Title:    "**Release 1.0.**",
			Line:     line(t, "**X7-06**"),
			Section:  "Always on",
			Exit:     "gate G7.",
			Exits:    1,
			ExitLine: line(t, "gate G7."),
		},
	}
}

func TestParseTODO(t *testing.T) {
	want := todoWant(t)
	src := []byte(strings.Join(todoLines, "\n") + "\n")
	for _, form := range []struct {
		name string
		src  []byte
	}{
		{"as written", src},
		{"with CRLF endings", bytes.ReplaceAll(src, []byte("\n"), []byte("\r\n"))},
		{"with no newline on the last line", bytes.TrimSuffix(src, []byte("\n"))},
	} {
		t.Run(form.name, func(t *testing.T) {
			got, err := ParseTODO(form.src)
			if err != nil {
				t.Fatalf("ParseTODO: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("ParseTODO:%s\nwant:%s", tasksString(got), tasksString(want))
			}
		})
	}
}

func tasksString(tasks []Task) string {
	var out strings.Builder
	for _, task := range tasks {
		fmt.Fprintf(&out, "\n  %+v", task)
	}
	return out.String()
}

func TestParseTODORejects(t *testing.T) {
	cases := []struct {
		name string
		src  string
		want string
	}{
		{
			name: "a mark outside the four",
			src:  "- [y] **X0-B01** `S` title\n",
			want: `line 1: starts with "- [" but is not a task line: "y" is not a space, "x", "~" or ">"`,
		},
		{
			name: "no mark at all",
			src:  "- [] **X0-B01** `S` title\n",
			want: `line 1: starts with "- [" but is not a task line: "]" is not a space, "x", "~" or ">"`,
		},
		{
			name: "nothing after the bracket",
			src:  "- [\n",
			want: `nothing follows "- ["`,
		},
		{
			name: "an ID not in bold",
			src:  "- [x] X0-B01 `S` title\n",
			want: `"**ID**" does not follow the mark`,
		},
		{
			name: "an ID never closed",
			src:  "- [x] **X0-B01 `S` title\n",
			want: `"**ID**" does not follow the mark`,
		},
		{
			name: "an ID of another shape, on the line it is",
			src:  "## E0\n\n- [x] **nonsense** title\n",
			want: `line 3: starts with "- [" but is not a task line: "nonsense" is not a task ID`,
		},
		{
			name: "a lower-case ID",
			src:  "- [x] **x0-b01** title\n",
			want: `"x0-b01" is not a task ID`,
		},
		{
			name: "two tasks under one ID",
			src:  "- [x] **X0-B01** `S` first\n- [ ] **X0-B01** `S` second\n",
			want: "line 2: task X0-B01 is already on line 1",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tasks, err := ParseTODO([]byte(c.src))
			if err == nil {
				t.Fatalf("ParseTODO returned %d task(s) and no error for %q", len(tasks), c.src)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %q, and does not say %q", err, c.want)
			}
			if tasks != nil {
				t.Fatalf("ParseTODO returned %d task(s) beside its error", len(tasks))
			}
		})
	}
}

func TestParseTODOSizes(t *testing.T) {
	cases := []struct {
		name      string
		afterID   string
		wantSize  string
		wantTitle string
	}{
		{"under a day", "`S` Write RFC 0009.", "S", "Write RFC 0009."},
		{"longer than a month", "`XL` Decompose this epoch.", "XL", "Decompose this epoch."},
		{"spaces around the size", "   `M`  spaced out  ", "M", "spaced out"},
		{"no size", "No size here.", "", "No size here."},
		{"nothing after the ID", "", "", ""},
		{"a title that opens with a path", "`docs/x.md` reflects reality.", "", "`docs/x.md` reflects reality."},
		{"a size glued to its title is not a size", "`L`eft to the reader", "", "`L`eft to the reader"},
		{"a word in backticks that is not a size", "`docs/TESTING-STATUS.md` reflects reality.", "", "`docs/TESTING-STATUS.md` reflects reality."},
		{"lower case is not a size", "`s` title", "", "`s` title"},
		{"a size and no title", "`L`", "L", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tasks, err := ParseTODO([]byte("- [ ] **X0-B01** " + c.afterID + "\n"))
			if err != nil {
				t.Fatalf("ParseTODO: %v", err)
			}
			if len(tasks) != 1 {
				t.Fatalf("ParseTODO returned %d task(s), want 1", len(tasks))
			}
			if got := tasks[0]; got.Size != c.wantSize || got.Title != c.wantTitle {
				t.Fatalf("size and title are %q and %q, want %q and %q", got.Size, got.Title, c.wantSize, c.wantTitle)
			}
		})
	}
}

func TestIsTaskID(t *testing.T) {
	yes := []string{"E0-D01", "E0-R04", "X0-B01", "E3-00", "E7-01", "A-01", "E3-B02e", "E3-B03b0", "E10-P16", "X12-B3c4"}
	for _, id := range yes {
		if !IsTaskID(id) {
			t.Errorf("IsTaskID(%q) is false", id)
		}
	}
	no := []string{"", "e0-b01", "E-B01", "E0-", "E0-B", "E0", "0-B01", "E0B01", "A-", "A-B01", "A", "B01", "RFC 0009", "E0-D01.", "E0-D01 ", "nonsense"}
	for _, id := range no {
		if IsTaskID(id) {
			t.Errorf("IsTaskID(%q) is true", id)
		}
	}
}

func task(id, mark string, needs ...string) Task {
	return Task{ID: id, Mark: mark, Needs: needs}
}

func TestAvailable(t *testing.T) {
	tasks := []Task{
		task("A", "x"),
		task("B", " ", "A"),
		task("C", " ", "B"),
		task("D", " ", "Z"),
		task("F", "~"),
		task("E", " ", "F"),
		task("G", " "),
		task("H", ">", "A"),
	}
	cases := map[string]bool{
		"A": true,  // done, and with nothing to wait for
		"B": true,  // its one need is done
		"C": false, // B is still open
		"D": false, // Z is in no file
		"E": true,  // F is owed: closed as work, which is what the mark means
		"G": true,  // nothing needed
		"H": true,  // in progress, and nothing it waits for
		"Z": false, // not a task
	}
	for id, want := range cases {
		if got := Available(tasks, id); got != want {
			t.Errorf("Available(%q) is %v, want %v", id, got, want)
		}
	}
}

func TestUnblocks(t *testing.T) {
	cases := []struct {
		name  string
		tasks []Task
		want  map[string]int
	}{
		{
			name:  "the chain in the brief",
			tasks: []Task{task("A", " ", "B"), task("B", " ", "C"), task("C", " "), task("D", " ")},
			want:  map[string]int{"A": 0, "B": 1, "C": 2, "D": 0},
		},
		{
			name:  "a chain four long is followed to its end",
			tasks: []Task{task("A", " ", "B"), task("B", " ", "C"), task("C", " ", "D"), task("D", " ")},
			want:  map[string]int{"A": 0, "B": 1, "C": 2, "D": 3},
		},
		{
			name:  "a task in progress is neither a key nor a count",
			tasks: []Task{task("A", ">", "B"), task("B", " "), task("C", " ", "B")},
			want:  map[string]int{"B": 1, "C": 0},
		},
		{
			name:  "an in-progress task inside a chain is passed through, not counted",
			tasks: []Task{task("A", " ", "B"), task("B", ">", "C"), task("C", " ")},
			want:  map[string]int{"A": 0, "C": 1},
		},
		{
			name:  "what is done already counts for nothing and is no key",
			tasks: []Task{task("A", "x"), task("B", " ", "A"), task("C", " ", "B")},
			want:  map[string]int{"B": 1, "C": 0},
		},
		{
			name:  "a dropped task counts as closed, so what it held back is reachable",
			tasks: []Task{task("D", "~"), task("A", " ", "D"), task("B", " ", "A")},
			want:  map[string]int{"A": 1, "B": 0},
		},
		{
			name:  "a dropped task that became reachable in its sleep is not finished in its turn",
			tasks: []Task{task("D", " "), task("X", "~", "D"), task("Y", " ", "X")},
			want:  map[string]int{"D": 0, "Y": 0},
		},
		{
			name:  "a task nothing can reach still unblocks what waits on it, were it done",
			tasks: []Task{task("A", " ", "Z"), task("B", " ", "A")},
			want:  map[string]int{"A": 1, "B": 0},
		},
		{
			name:  "what waits on a task that was reachable already is not credited",
			tasks: []Task{task("A", " "), task("B", " "), task("C", " ", "B"), task("D", " ", "A", "C")},
			want:  map[string]int{"A": 0, "B": 1, "C": 0, "D": 0},
		},
		{
			name:  "a cycle ends",
			tasks: []Task{task("A", " ", "B"), task("B", " ", "A"), task("C", " ", "A")},
			want:  map[string]int{"A": 2, "B": 2, "C": 0},
		},
		{
			name:  "two tasks needing the same one are both unblocked by it",
			tasks: []Task{task("A", " "), task("B", " ", "A"), task("C", " ", "A")},
			want:  map[string]int{"A": 2, "B": 0, "C": 0},
		},
		{
			name:  "no tasks",
			tasks: nil,
			want:  map[string]int{},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := Unblocks(c.tasks); !reflect.DeepEqual(got, c.want) {
				t.Fatalf("Unblocks is %v, want %v", got, c.want)
			}
		})
	}
}
