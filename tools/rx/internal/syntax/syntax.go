// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package syntax gives scanners a view of a source file that holds only code.
package syntax

import (
	"strings"
	"unicode/utf8"
)

// Kind is a file's lexical family.
type Kind int

const (
	Other    Kind = iota // left as it is
	Rust                 // .rs and .rt
	AnTT                 // .antt
	Starlark             // BUILD.bazel, MODULE.bazel and .bzl
	TOML
	Shell // .sh, Dockerfile
)

// KindOf says which family a repository path is in.
func KindOf(path string) Kind {
	name := path
	if i := strings.LastIndexByte(name, '/'); i >= 0 {
		name = name[i+1:]
	}
	switch {
	case strings.HasSuffix(path, ".rs"), strings.HasSuffix(path, ".rt"):
		return Rust
	case strings.HasSuffix(path, ".antt"):
		return AnTT
	case strings.HasSuffix(path, ".bazel"), strings.HasSuffix(path, ".bzl"),
		name == "BUILD", name == "WORKSPACE":
		return Starlark
	case strings.HasSuffix(path, ".toml"):
		return TOML
	case strings.HasSuffix(path, ".sh"), name == "Dockerfile", strings.HasPrefix(name, "Dockerfile."):
		return Shell
	}
	return Other
}

// Code returns src with every comment, and the contents of every string and
// character literal, replaced by spaces. The quotes stay, and so does every
// newline, so a position in the result is the same position in the source.
//
// A scanner that reads this cannot mistake a word in prose for a word in code.
// F's first `unsafe` counter read `lint-unsafe` out of one of its own error
// messages, and took a function's whole body for an `unsafe` block because of
// an attribute (TODO E0-B21); both are what this view is for.
func Code(path string, src []byte) []byte {
	return view(path, src, false)
}

// NoComments returns src with every comment replaced by spaces and string
// literals left as they are. It is for a scanner that reads paths and other
// text a program holds in a string, where Code would hand it blank paper.
func NoComments(path string, src []byte) []byte {
	return view(path, src, true)
}

func view(path string, src []byte, keepStrings bool) []byte {
	switch KindOf(path) {
	case Rust:
		return rust(src, keepStrings)
	case AnTT:
		return lineComment(src, "--")
	case Starlark:
		return python(src, keepStrings)
	case TOML, Shell:
		return hash(src)
	}
	return src
}

// hash blanks `#` comments, and nothing else.
func hash(src []byte) []byte {
	out := clone(src)
	i := 0
	for i < len(src) {
		if src[i] == '#' && atWordStart(src, i) {
			j := i
			for j < len(src) && src[j] != '\n' {
				j++
			}
			blank(out, i, j)
			i = j
			continue
		}
		i++
	}
	return out
}

// atWordStart says whether i does not continue an identifier, so that `a#b`
// in a shell word is not a comment.
func atWordStart(src []byte, i int) bool {
	if i == 0 {
		return true
	}
	c := src[i-1]
	return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_')
}

// lineComment blanks every `--` (or other marker) to the end of its line.
func lineComment(src []byte, marker string) []byte {
	out := clone(src)
	i := 0
	for i < len(src) {
		if strings.HasPrefix(string(src[i:]), marker) {
			j := i
			for j < len(src) && src[j] != '\n' {
				j++
			}
			blank(out, i, j)
			i = j
			continue
		}
		i++
	}
	return out
}

func clone(src []byte) []byte {
	out := make([]byte, len(src))
	copy(out, src)
	return out
}

// blank replaces [i, j) with spaces, keeping newlines.
func blank(out []byte, i, j int) {
	for k := i; k < j && k < len(out); k++ {
		if out[k] != '\n' {
			out[k] = ' '
		}
	}
}

func rust(src []byte, keepStrings bool) []byte {
	out := clone(src)
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '/' && i+1 < len(src) && src[i+1] == '/':
			j := lineEnd(src, i)
			blank(out, i, j)
			i = j
		case c == '/' && i+1 < len(src) && src[i+1] == '*':
			j := blockEnd(src, i)
			blank(out, i, j)
			i = j
		// A string is always skipped, so that a `//` inside one is not taken
		// for a comment; whether its contents are blanked is the view's choice.
		case (c == 'r' || c == 'b') && !identByte(before(src, i)):
			if open, close, ok := rawStringEnd(src, i); ok {
				if !keepStrings {
					blank(out, open+1, close)
				}
				i = close + 1
			} else {
				i++
			}
		case c == '"':
			// The quotes stay: a scanner may need to see that a string is there.
			j := stringEnd(src, i+1, '"')
			if !keepStrings {
				blank(out, i+1, j-1)
			}
			i = j
		case c == '\'':
			if j, ok := charEnd(src, i); ok {
				if !keepStrings {
					blank(out, i+1, j-1)
				}
				i = j
			} else {
				// A lifetime or a label, which is code.
				i++
			}
		default:
			i++
		}
	}
	return out
}

func before(src []byte, i int) byte {
	if i == 0 {
		return 0
	}
	return src[i-1]
}

func identByte(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_'
}

func lineEnd(src []byte, i int) int {
	for i < len(src) && src[i] != '\n' {
		i++
	}
	return i
}

// blockEnd returns the index after a `/* .. */` comment, which nests.
func blockEnd(src []byte, i int) int {
	depth := 0
	for i+1 < len(src) {
		if src[i] == '/' && src[i+1] == '*' {
			depth++
			i += 2
			continue
		}
		if src[i] == '*' && src[i+1] == '/' {
			depth--
			i += 2
			if depth == 0 {
				return i
			}
			continue
		}
		i++
	}
	return len(src)
}

// rawStringEnd returns the offsets of the quotes of a raw string that starts
// at i, which is `r"…"` or `br"…"` with any number of hashes. A raw identifier
// such as `r#fn` is not one.
func rawStringEnd(src []byte, i int) (open, close int, ok bool) {
	j := i
	if src[j] == 'b' {
		j++
	}
	if j >= len(src) || src[j] != 'r' {
		return 0, 0, false
	}
	j++
	hashes := 0
	for j < len(src) && src[j] == '#' {
		hashes++
		j++
	}
	if j >= len(src) || src[j] != '"' {
		return 0, 0, false
	}
	open = j
	for j++; j < len(src); j++ {
		if src[j] != '"' {
			continue
		}
		k := j + 1
		h := 0
		for k < len(src) && src[k] == '#' && h < hashes {
			k++
			h++
		}
		if h == hashes {
			return open, j, true
		}
	}
	return open, len(src), true
}

// stringEnd returns the index after the closing quote of a string whose body
// starts at i. A backslash escapes the next byte, a newline included.
func stringEnd(src []byte, i int, quote byte) int {
	for i < len(src) {
		switch src[i] {
		case '\\':
			i += 2
		case quote:
			return i + 1
		default:
			i++
		}
	}
	return len(src)
}

// charEnd returns the index after a character literal that starts at i, or
// ok == false when the quote opens a lifetime or a label instead.
func charEnd(src []byte, i int) (int, bool) {
	if i+1 >= len(src) {
		return 0, false
	}
	if src[i+1] == '\\' {
		// The byte after the backslash is escaped, even when it is a quote.
		return stringEnd(src, i+3, '\''), true
	}
	r, width := utf8.DecodeRune(src[i+1:])
	if r == utf8.RuneError && width <= 1 {
		return 0, false
	}
	if i+1+width < len(src) && src[i+1+width] == '\'' {
		return i + 2 + width, true
	}
	return 0, false
}

// python blanks `#` comments and string contents in a Starlark file.
func python(src []byte, keepStrings bool) []byte {
	out := clone(src)
	i := 0
	for i < len(src) {
		c := src[i]
		switch {
		case c == '#' && !identByte(before(src, i)):
			j := lineEnd(src, i)
			blank(out, i, j)
			i = j
		case c == '"' || c == '\'':
			// A string is skipped whole either way, so that a `#` inside one
			// is not taken for a comment.
			quote := c
			if triple(src, i, quote) {
				j := tripleEnd(src, i+3, quote)
				if !keepStrings {
					blank(out, i+3, j-3)
				}
				i = j
				continue
			}
			if before(src, i) == 'r' && !identByte(before(src, i-1)) {
				// A raw string: no byte escapes the next one.
				j := i + 1
				for j < len(src) && src[j] != quote && src[j] != '\n' {
					j++
				}
				if !keepStrings {
					blank(out, i+1, j)
				}
				i = j + 1
				continue
			}
			j := stringEnd(src, i+1, quote)
			if !keepStrings {
				blank(out, i+1, j-1)
			}
			i = j
		default:
			i++
		}
	}
	return out
}

func triple(src []byte, i int, quote byte) bool {
	return i+2 < len(src) && src[i+1] == quote && src[i+2] == quote
}

// tripleEnd returns the index after a triple-quoted string's closing quotes.
func tripleEnd(src []byte, i int, quote byte) int {
	for i+2 < len(src) {
		if src[i] == '\\' {
			i += 2
			continue
		}
		if src[i] == quote && src[i+1] == quote && src[i+2] == quote {
			return i + 3
		}
		i++
	}
	return len(src)
}
