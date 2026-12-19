// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"fmt"
	"strings"
)

// Intent is where a change starts: `intent/NNNN-short-name/intent.md`, with
// `spec.md` and `plan.md` beside it.
type Intent struct {
	ID     string // "0003", from the front matter's `id:`; must equal the directory's number
	Status string // front matter `status:` with any trailing "# comment" removed
	Title  string // first "# " heading of intent.md, or ""
	Dir    string // the directory, e.g. "intent/0003-authority-that-can-be-taken-back"
}

// ParseIntent reads an intent directory. files holds its files by name
// ("intent.md", "spec.md", "plan.md"); intent.md must be present. The front
// matter is the block between the first two lines that are exactly "---".
//
// The number is permanent, and an intent is cited by it, so an intent.md
// whose `id:` is not its directory's is one nobody can find from a citation.
func ParseIntent(dir string, files map[string][]byte) (Intent, error) {
	src, ok := files["intent.md"]
	if !ok {
		return Intent{}, fmt.Errorf("%s: has no intent.md", dir)
	}
	number, _, ok := splitName(dir, "")
	if !ok {
		return Intent{}, fmt.Errorf("%s: directory name is not NNNN-short-name", dir)
	}
	lines := splitLines(src)
	// Front matter runs from the first line that is exactly "---" to the
	// next one.
	start, end := -1, -1
	for i, line := range lines {
		if line != "---" {
			continue
		}
		if start < 0 {
			start = i
		} else {
			end = i
			break
		}
	}
	if end < 0 {
		return Intent{}, fmt.Errorf("%s/intent.md: no front matter between two lines that are \"---\"", dir)
	}
	front := frontMatter(lines[start+1 : end])
	in := Intent{ID: front["id"], Status: front["status"], Dir: dir}
	switch {
	case in.ID == "":
		return Intent{}, fmt.Errorf("%s/intent.md: front matter states no id", dir)
	case in.ID != number:
		return Intent{}, fmt.Errorf("%s/intent.md: states id %s, and its directory is %s", dir, in.ID, number)
	}
	for _, line := range lines[end+1:] {
		if title, ok := strings.CutPrefix(line, "# "); ok {
			in.Title = strings.TrimSpace(title)
			break
		}
	}
	return in, nil
}

// frontMatter reads the top-level `key: value` lines of a block of front
// matter. The first statement of a key is the one kept.
func frontMatter(lines []string) map[string]string {
	fields := make(map[string]string)
	for _, line := range lines {
		key, value, ok := strings.Cut(line, ":")
		if !ok || key == "" || strings.TrimSpace(key) != key {
			continue
		}
		if _, seen := fields[key]; !seen {
			fields[key] = scalar(value)
		}
	}
	return fields
}

// scalar reads one value as YAML would: quoted text is taken as written, and
// a `#` that stands apart from what precedes it opens a comment.
func scalar(value string) string {
	value = strings.TrimSpace(value)
	if value == "" || value[0] == '#' {
		return ""
	}
	if value[0] == '"' || value[0] == '\'' {
		if close := strings.IndexByte(value[1:], value[0]); close >= 0 {
			return value[1 : close+1]
		}
	}
	if i := strings.Index(value, " #"); i >= 0 {
		value = value[:i]
	}
	return strings.TrimSpace(value)
}
