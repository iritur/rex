// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// RFC is one decision: `docs/rfc/NNNN-words.md`.
type RFC struct {
	Path         string // repository path
	Number       string // from the file name: "0016"
	StatedNumber string // from the title line
	Title        string // after "# RFC NNNN: "
	Status       string // after "- Status: " on the first such bullet, or ""
	Template     bool   // file name is NNNN-template.md
}

var (
	// rfcOpens is the first line of an RFC: `# RFC 0016: Four words cross a
	// core boundary, and nothing else does`.
	rfcOpens = regexp.MustCompile(`^# RFC ([0-9]{4}): (.*)$`)

	// rfcCited is a citation: `RFC 0016`. Four digits and a word boundary on
	// either side, so `XRFC 0016` and `RFC 00160` are not one.
	rfcCited = regexp.MustCompile(`\bRFC\s+([0-9]{4})\b`)

	statusBullet = "- Status: "
)

// ParseRFC reads one. The file name is NNNN-*.md and the first line is
// "# RFC NNNN: Title". It is an error for the two numbers to differ, or for
// either to be missing.
//
// The number is what a citation carries, so a file whose name and title line
// disagree is one a citation names by accident.
func ParseRFC(path string, text []byte) (RFC, error) {
	number, words, ok := splitName(path, ".md")
	if !ok {
		return RFC{}, fmt.Errorf("%s: file name is not NNNN-words.md", path)
	}
	r := RFC{Path: path, Number: number, Template: words == "template"}
	lines := splitLines(text)
	if len(lines) == 0 {
		return RFC{}, fmt.Errorf("%s: is empty, so it does not open with \"# RFC %s: title\"", path, number)
	}
	open := rfcOpens.FindStringSubmatch(lines[0])
	if open == nil {
		return RFC{}, fmt.Errorf("%s: does not open with \"# RFC NNNN: title\"", path)
	}
	r.StatedNumber, r.Title = open[1], strings.TrimSpace(open[2])
	if r.StatedNumber != r.Number {
		return RFC{}, fmt.Errorf("%s: is filed under %s and its title line says %s", path, r.Number, r.StatedNumber)
	}
	for _, line := range lines {
		if status, ok := strings.CutPrefix(line, statusBullet); ok {
			r.Status = strings.TrimSpace(status)
			break
		}
	}
	return r, nil
}

// RFCRefs returns every "RFC NNNN" cited in text, sorted and without duplicates.
func RFCRefs(text []byte) []string {
	var out []string
	for _, m := range rfcCited.FindAllSubmatch(text, -1) {
		if id := string(m[1]); !slices.Contains(out, id) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

// MissingRFCRefs returns the numbers cited in texts that no loaded RFC has.
func MissingRFCRefs(loaded []RFC, texts ...[]byte) []string {
	var out []string
	for _, text := range texts {
		for _, ref := range RFCRefs(text) {
			if !slices.Contains(out, ref) && !slices.ContainsFunc(loaded, func(r RFC) bool { return r.Number == ref }) {
				out = append(out, ref)
			}
		}
	}
	slices.Sort(out)
	return out
}
