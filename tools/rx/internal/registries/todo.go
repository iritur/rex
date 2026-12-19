// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Task is one entry of TODO.md: its line, and the indented block under it.
type Task struct {
	ID       string // "E0-D01"
	Mark     string // " ", "x", "~" or ">": to do, done, dropped or owed, in progress
	Size     string // "S", "M", "L", "XL" or ""
	Title    string
	Line     int      // 1-based line of the task line
	Section  string   // text of the nearest "## " heading above the task
	Exit     string   // text of its *exit:* lines joined with "\n", or ""
	Exits    int      // number of *exit:* lines (a task must have exactly one)
	ExitLine int      // 1-based line of the first *exit:* line, 0 if none
	Needs    []string // task IDs from *needs:* lines, in order, duplicates removed
	Cadence  string   // text of its *cadence:* lines, or ""
	Body     []string // indented continuation lines that are not field lines, trimmed, without empties
}

// taskID is the grammar of a task ID. Three shapes are in the file: an epoch
// and a movement (`E0-B01`: `D` decide, `B` build, `P` prove, `R` release),
// an epoch without one (`E3-00`, `E7-01`), and an always-on item (`A-01`). A
// lowercase letter and digits may follow the number, as the decompositions
// use: `E3-B02e`, `E3-B03b0`. rex numbers its epochs `X`; F numbered them `E`.
var taskID = regexp.MustCompile(`^(?:[EX][0-9]+-(?:[DBPR])?[0-9]+[a-z]?[0-9]*|A-[0-9]+[a-z]?[0-9]*)$`)

// IsTaskID says whether id has the shape of a TODO.md task ID.
func IsTaskID(id string) bool {
	return taskID.MatchString(id)
}

// The labels a line of a task's block can open with. What follows the label
// is the field's text.
const (
	exitLabel    = "*exit:*"
	needsLabel   = "*needs:*"
	cadenceLabel = "*cadence:*"
)

// ParseTODO returns every task in reading order. It is an error for a line to
// start with "- [" and not parse as a task line, and for two tasks to share an ID.
func ParseTODO(src []byte) ([]Task, error) {
	var (
		tasks   []Task
		seen    = make(map[string]int)
		section string
		block   = -1
	)
	for i, line := range splitLines(src) {
		if line == "" || line[0] == ' ' || line[0] == '\t' {
			if block >= 0 {
				readLine(&tasks[block], i+1, line)
			}
			continue
		}
		// A line at column 0 ends the block above it, as it ends the list
		// item in Markdown: the note under a gate quote is not the last
		// task's.
		block = -1
		switch {
		case strings.HasPrefix(line, "## "):
			section = strings.TrimSpace(line[len("## "):])
		case strings.HasPrefix(line, "- ["):
			t, err := parseTaskLine(line)
			if err != nil {
				return nil, fmt.Errorf("line %d: starts with \"- [\" but is not a task line: %w", i+1, err)
			}
			if first, dup := seen[t.ID]; dup {
				return nil, fmt.Errorf("line %d: task %s is already on line %d; IDs are permanent and unique", i+1, t.ID, first)
			}
			seen[t.ID] = i + 1
			t.Line, t.Section = i+1, section
			tasks = append(tasks, t)
			block = len(tasks) - 1
		}
	}
	return tasks, nil
}

// parseTaskLine reads `- [x] **E0-D01** `S` title`. It fails rather than
// skips: a task the parser drops is a task the graph does not have, and
// nothing downstream can see that it is missing.
func parseTaskLine(line string) (Task, error) {
	rest, _ := strings.CutPrefix(line, "- [")
	if rest == "" {
		return Task{}, errors.New(`nothing follows "- ["`)
	}
	mark, width := utf8.DecodeRuneInString(rest)
	if !slices.Contains([]rune{' ', 'x', '~', '>'}, mark) {
		return Task{}, fmt.Errorf("%q is not a space, \"x\", \"~\" or \">\"", string(mark))
	}
	rest, ok := strings.CutPrefix(rest[width:], "] **")
	if !ok {
		return Task{}, errors.New("\"**ID**\" does not follow the mark")
	}
	id, rest, ok := strings.Cut(rest, "**")
	if !ok {
		return Task{}, errors.New("\"**ID**\" does not follow the mark")
	}
	if !IsTaskID(id) {
		return Task{}, fmt.Errorf("%q is not a task ID", id)
	}
	size, title := splitSize(rest)
	return Task{ID: id, Mark: string(mark), Size: size, Title: title}, nil
}

// splitSize splits what follows `**ID**` into the size and the title. The
// size is a backticked S, M, L or XL, and nothing else in backticks is: a
// title may open with backticks of its own, as `A-01` opens with a path.
func splitSize(rest string) (size, title string) {
	rest = strings.TrimLeft(rest, " \t")
	if strings.HasPrefix(rest, "`") {
		if close := strings.IndexByte(rest[1:], '`'); close >= 0 {
			word, after := rest[1:close+1], rest[close+2:]
			if slices.Contains([]string{"S", "M", "L", "XL"}, word) && (after == "" || after[0] == ' ' || after[0] == '\t') {
				return word, strings.TrimSpace(after)
			}
		}
	}
	return "", strings.TrimSpace(rest)
}

// readLine puts one line of a task's block where it belongs. A field line
// opens with a label, a blank line is nothing, and everything else is prose.
func readLine(t *Task, n int, line string) {
	text := strings.TrimSpace(line)
	switch {
	case strings.HasPrefix(text, exitLabel):
		t.Exits++
		if t.ExitLine == 0 {
			t.ExitLine = n
		}
		t.Exit = joinLine(t.Exit, strings.TrimSpace(text[len(exitLabel):]))
	case strings.HasPrefix(text, needsLabel):
		for _, id := range needIDs(text[len(needsLabel):]) {
			if !slices.Contains(t.Needs, id) {
				t.Needs = append(t.Needs, id)
			}
		}
	case strings.HasPrefix(text, cadenceLabel):
		t.Cadence = joinLine(t.Cadence, strings.TrimSpace(text[len(cadenceLabel):]))
	case text != "":
		t.Body = append(t.Body, text)
	}
}

// joinLine appends the next line of a field to the ones before it.
func joinLine(before, next string) string {
	switch {
	case before == "":
		return next
	case next == "":
		return before
	}
	return before + "\n" + next
}

// needIDs picks the task IDs out of the text of a `*needs:*` line. The file
// writes prose around them — `E0-D02 (refusals are reported in the error
// space)`, or `— (…)` for none — so every run of bytes an ID can hold is a
// token, and a token is a need only when the whole of it is one. Backticks
// and asterisks belong to a token, so an ID in either is a mention and not a
// need: "rather than the whole of `E3-P01`" names none.
func needIDs(text string) []string {
	var out []string
	for _, token := range strings.FieldsFunc(text, endsToken) {
		if IsTaskID(token) {
			out = append(out, token)
		}
	}
	return out
}

// endsToken says whether r ends a token of a `*needs:*` line. It is in no
// task ID, and it is not a backtick or an asterisk, which stay in a token so
// that an ID inside either is a mention rather than a need.
func endsToken(r rune) bool {
	return !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '-' || r == '`' || r == '*')
}

// Available says whether every task in id's needs is marked done. A need that
// names no task makes it unavailable.
func Available(tasks []Task, id string) bool {
	done := markedDone(tasks)
	for _, t := range tasks {
		if t.ID == id {
			return everyNeedDone(t, done)
		}
	}
	return false
}

// Unblocks maps each open task (Mark " ") to how many open tasks become
// reachable, directly or through a chain, if it is done. A task is reachable
// when every one of its needs is done.
//
// Only what the task itself makes reachable is counted, and each of those is
// finished in its turn, which is what follows a chain to its end. What was
// reachable before is not credited to it, and a closed task (`x`, `~`) is
// never finished again.
func Unblocks(tasks []Task) map[string]int {
	out := make(map[string]int)
	already := markedDone(tasks)
	for _, start := range tasks {
		if start.Mark != " " {
			continue
		}
		out[start.ID] = 0
		done := make(map[string]bool, len(tasks)+1)
		for id, is := range already {
			done[id] = is
		}
		done[start.ID] = true
		for changed := true; changed; {
			changed = false
			for _, t := range tasks {
				if done[t.ID] || t.Mark == "~" || everyNeedDone(t, already) || !everyNeedDone(t, done) {
					continue
				}
				done[t.ID], changed = true, true
				if t.Mark == " " {
					out[start.ID]++
				}
			}
		}
	}
	return out
}

// markedDone is the set of task IDs closed as work. `x` is done and `~` is
// closed too: a dropped task is not to be done again, and an owed one is a
// measurement no machine of this project may take, so neither is ever
// available. What waiting on them means is said by the debt register and the
// task's reason, not by the work order.
func markedDone(tasks []Task) map[string]bool {
	done := make(map[string]bool, len(tasks))
	for _, t := range tasks {
		if t.Mark == "x" || t.Mark == "~" {
			done[t.ID] = true
		}
	}
	return done
}

// everyNeedDone says whether every need of t is in done. A need that names no
// task is never done: the file says the task waits on something, and nothing
// can be found to have finished it.
func everyNeedDone(t Task, done map[string]bool) bool {
	for _, need := range t.Needs {
		if !done[need] {
			return false
		}
	}
	return true
}
