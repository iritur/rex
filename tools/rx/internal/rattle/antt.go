// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"bytes"
	"strings"
	"unicode"
	"unicode/utf8"
)

// AnTT is the language of a clause, of `specs/` and of `proofs/`. A reader of
// contracts needs three things of it, and none of them is its meaning: where a
// comment or a string ends, where a block's closing brace is, and its words.

// anttSkip returns the end of the comment or string that starts at i, or i
// when none does.
//
// A line comment is `--` at the start of the text, after a space or after a
// newline. After a tab or a no-break space it is two minuses and code, which
// is one of the ways Rattle's threat model says text can look like a comment
// and hide what follows; the same rule is applied here, so nothing is hidden.
func anttSkip(src []byte, i int) int {
	if i+1 < len(src) && src[i] == '-' && src[i+1] == '-' && (i == 0 || src[i-1] == ' ' || src[i-1] == '\n') {
		return lineEnd(src, i)
	}
	if bytes.HasPrefix(src[i:], []byte("{-")) {
		return nestedEnd(src, i, "{-", "-}")
	}
	if src[i] == '"' {
		return quotedEnd(src, i)
	}
	return i
}

// lineEnd is the offset of the newline after i, or the end of the text.
func lineEnd(src []byte, i int) int {
	if j := bytes.IndexByte(src[i:], '\n'); j >= 0 {
		return i + j
	}
	return len(src)
}

// nestedEnd is the offset just past the closing half of the nested comment
// or block comment that opens at i.
func nestedEnd(src []byte, i int, open, close string) int {
	depth, j := 1, i+len(open)
	for depth > 0 {
		if j >= len(src) {
			return len(src)
		}
		switch {
		case bytes.HasPrefix(src[j:], []byte(open)):
			depth, j = depth+1, j+len(open)
		case bytes.HasPrefix(src[j:], []byte(close)):
			depth, j = depth-1, j+len(close)
		default:
			j++
		}
	}
	return j
}

// quotedEnd is the offset just past the string whose quote is at i. A
// backslash begins an escape. The string ends at its closing quote and
// nowhere else: in Rattle's dialect an ordinary string may run over several
// lines, as a test table of the compiler's own sources does.
func quotedEnd(src []byte, i int) int {
	for j := i + 1; j < len(src); j++ {
		switch src[j] {
		case '\\':
			j++
		case '"':
			return j + 1
		}
	}
	return len(src)
}

// AnttEnd returns the offset of the brace that closes the AnTT block whose
// opening brace is at i, or -1. A comment's or a string's braces are not
// counted.
func AnttEnd(src []byte, i int) int {
	return anttEnd(src, i, '{', '}')
}

func anttEnd(src []byte, i int, open, close byte) int {
	depth, j := 1, i+1
	for j < len(src) {
		if k := anttSkip(src, j); k != j {
			j = k
			continue
		}
		switch src[j] {
		case open:
			depth++
		case close:
			depth--
			if depth == 0 {
				return j
			}
		}
		j++
	}
	return -1
}

// Blank returns the text with every comment replaced by spaces and its
// strings kept, at the same offsets: what a reader of the words sees.
func Blank(src []byte) []byte {
	out := append([]byte(nil), src...)
	for i := 0; i < len(out); {
		j := anttSkip(out, i)
		if j == i {
			i++
			continue
		}
		if out[i] == '"' { // a string is kept: its path may be a name
			i = j
			continue
		}
		for k := i; k < j && k < len(out); k++ {
			if out[k] != '\n' {
				out[k] = ' '
			}
		}
		i = j
	}
	return out
}

// The brackets of AnTT text, and what separates the items of a list. A path
// such as `specs.larger` or `x.new` is one word, and so is an operator
// written without spaces.
const (
	opens      = "([{⦃⟨"
	closes     = ")]}⦄⟩"
	separators = ",;|"
)

// Words returns the words of AnTT text, in order and as written: names,
// numbers, strings and brackets. A λ's dot is cut off the word before it.
func Words(text []byte) []string {
	var out []string
	start := -1
	flush := func(end int) {
		if start < 0 {
			return
		}
		w := string(text[start:end])
		if len(w) > 1 && w[len(w)-1] == '.' && w[0] != '.' {
			w = w[:len(w)-1]
		}
		out = append(out, w)
		start = -1
	}
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRune(text[i:])
		switch {
		case r == '"':
			j := quotedEnd(text, i)
			flush(i)
			out = append(out, string(text[i:j]))
			i = j
			continue
		case unicode.IsSpace(r):
			flush(i)
		case strings.ContainsRune(opens+closes+separators, r):
			flush(i)
			out = append(out, string(r))
		default:
			if start < 0 {
				start = i
			}
		}
		i += size
	}
	flush(len(text))
	return out
}

// A Pattern is one pattern of AnTT text: the arm of an `elim` or what a `let`
// binds. Its Words are what a reader takes to be a comparison.
type Pattern struct {
	Kind  string // "arm" or "let"
	Line  int
	Words []string
}

// Patterns returns each pattern of AnTT text: what stands before a `↦`, back
// to the arm's `[` or `|`, and what stands between a `let` and its `=`.
func Patterns(code []byte) []Pattern {
	ws := Words(code)
	var out []Pattern
	depth := 0
	for i, w := range ws {
		switch {
		case isOpen(w):
			depth++
			continue
		case isClose(w):
			depth--
			continue
		case w == "↦":
			j := i - 1
			for j >= 0 && ws[j] != "|" && ws[j] != "[" {
				j--
			}
			out = append(out, Pattern{Kind: "arm", Words: ws[j+1 : i]})
		case w == "let":
			j, d := i+1, 0
			for j < len(ws) && !(d == 0 && (ws[j] == "=" || ws[j] == ":")) {
				if isOpen(ws[j]) {
					d++
				} else if isClose(ws[j]) {
					d--
				}
				j++
			}
			out = append(out, Pattern{Kind: "let", Words: ws[i+1 : j]})
		}
	}
	return out
}

func isOpen(w string) bool  { return len(w) == 1 && strings.ContainsRune(opens, rune(w[0])) }
func isClose(w string) bool { return len(w) == 1 && strings.ContainsRune(closes, rune(w[0])) }
