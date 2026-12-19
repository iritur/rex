// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package registries parses the files rex governs itself by: the task list,
// the decision record, the intents and the claims. Every format is F's, so
// F's files are the fixtures, and where a rule here and a file disagree the
// file is the specification.
package registries

import (
	"regexp"
	"strings"
)

// entryName is the shape of an entry's name in the RFC, the intent and the
// claim registries: four digits, a dash, and words. The digits are the
// entry's address and what a citation carries. `README.md`, `snapshot.json`
// and `baselines/` do not match, which is how they are left alone without a
// list of their names.
var entryName = regexp.MustCompile(`^([0-9]{4})-(.+)$`)

// splitName splits the last element of path, once ext is taken off, into its
// number and its words. ok is false for a name that is not an entry's.
func splitName(path, ext string) (number, words string, ok bool) {
	name := baseName(path)
	if !strings.HasSuffix(name, ext) {
		return "", "", false
	}
	m := entryName.FindStringSubmatch(strings.TrimSuffix(name, ext))
	if m == nil {
		return "", "", false
	}
	return m[1], m[2], true
}

// baseName is the last element of a repository path.
func baseName(path string) string {
	path = strings.TrimRight(path, "/")
	if i := strings.LastIndexByte(path, '/'); i >= 0 {
		return path[i+1:]
	}
	return path
}

// splitLines returns the lines of src without their endings. A last line with
// no newline is a line; the nothing after a final newline is not.
func splitLines(src []byte) []string {
	var out []string
	for line := range strings.Lines(string(src)) {
		out = append(out, strings.TrimRight(line, "\r\n"))
	}
	return out
}
