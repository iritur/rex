// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package rattle reads Rattle's text: the items of a `.rt` or `.rs` file with
// the contracts written in it, and the declarations of an `.antt` file.
//
// It reads and it does not resolve. What a name in a clause means is what the
// compiler says it means, and only the compiler says that; this package says
// what is written and where, which is what a person needs in order to read a
// contract and everything it rests on. Where the text cannot be read — a
// clause whose brace is never closed, a bracket with no pair — the error
// names the place, and a caller that passes for having read nothing is wrong
// (AGENTS.md, rule 13).
//
// The grammar is Rattle's, as its own reference states it at the commit
// `tools/toolchain/pin.toml` names: a contract is written only in a `.rt`
// file; its clauses stand after a signature and in any order; each is AnTT
// text in braces.
package rattle

import (
	"bytes"
	"errors"
	"fmt"
	"unicode/utf8"
)

// Kind is what a token is.
type Kind uint8

const (
	Word   Kind = iota // an identifier or a keyword
	Num                // a literal number, its suffix included
	Str                // a string or character literal
	Life               // a lifetime or a loop label
	Punct              // an operator or a bracket
	Clause             // a contract clause or a ghost member: AnTT text in braces
)

func (k Kind) String() string {
	return [...]string{"Word", "Num", "Str", "Life", "Punct", "Clause"}[k]
}

// Tok is one token of a file.
type Tok struct {
	Kind Kind
	Text string // as written; for a Clause, the AnTT between its braces
	Pos  int    // byte offset of the first character
	End  int    // byte offset just past the last
	Line int    // 1-based

	// The rest is of a Clause.
	Word string // requires, ensures, always, total_if, panics_only_if, canceled, spec, ghost or prove
	Name string // the name a clause was given, `io`, or a ghost member's
	Star bool   // written with a `*`: raw memory
	Type string // a ghost member's type, as written
}

// clauses are the words that open a clause. `ghost` stands apart: it opens
// an import block, a ghost parameter or a ghost member, each told from the
// next word.
var clauseWords = map[string]bool{
	"requires": true, "ensures": true, "always": true, "total_if": true,
	"panics_only_if": true, "canceled": true, "spec": true, "ghost": true,
	"prove": true,
}

// Lex returns the tokens of a file, without its whitespace and comments. A
// `.rt` file may hold contracts and a `.rs` file may not, so contracts says
// whether to read clauses; in a `.rs` file the same words are identifiers.
func Lex(src []byte, contracts bool) ([]Tok, error) {
	var toks []Tok
	line, i := 1, 0
	more := func() bool {
		for i < len(src) {
			switch c := src[i]; {
			case c == '\n':
				line++
			case c == ' ', c == '\t', c == '\r', c == 0:
			case bytes.HasPrefix(src[i:], []byte{0xef, 0xbb, 0xbf}): // a byte-order mark
				i += 2
			case bytes.HasPrefix(src[i:], []byte("//")):
				i = lineEnd(src, i)
				continue
			case bytes.HasPrefix(src[i:], []byte("/*")):
				j := nestedEnd(src, i, "/*", "*/")
				line += bytes.Count(src[i:j], []byte{'\n'})
				i = j
				continue
			default:
				return true
			}
			i++
		}
		return false
	}
	for more() {
		start, at := i, line
		var t Tok
		var err error
		switch c := src[i]; {
		case c == '"':
			t = Tok{Kind: Str, Text: string(src[i:quotedEnd(src, i)])}
		case c == 'b' || c == 'c' || c == 'r':
			switch pfx := rawPrefix(src, i); {
			case pfx != "":
				// The hashes come next, and the quote that opens the string after them.
				hashes, q := 0, i+len(pfx)
				for q+hashes < len(src) && src[q+hashes] == '#' {
					hashes++
				}
				end := rawEnd(src, q+hashes, hashes)
				t = Tok{Kind: Str, Text: string(src[i:end])}
			case isPrefixed(src, i, `"`):
				t = Tok{Kind: Str, Text: string(src[i:quotedEnd(src, i+1)])}
			default:
				t, err = clauseOrWord(src, i, at, contracts, toks)
			}
		case isWordStart(c):
			t, err = clauseOrWord(src, i, at, contracts, toks)
		case c == '\'':
			t = quote(src, i, at)
		case c >= '0' && c <= '9':
			t = number(src, i, at)
		default:
			if c < utf8.RuneSelf {
				t = Tok{Kind: Punct, Text: punct(src, i)}
			} else {
				_, size := utf8.DecodeRune(src[i:])
				t = Tok{Kind: Punct, Text: string(src[i : i+size])}
			}
		}
		if err != nil {
			return nil, err
		}
		t.Pos, t.Line = start, at
		if t.End == 0 {
			t.End = start + len(t.Text)
		}
		// A string or a clause may run over several lines.
		line += bytes.Count(src[start:t.End], []byte{'\n'})
		toks = append(toks, t)
		i = t.End
	}
	return toks, nil
}

func isWordStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= utf8.RuneSelf
}

// clauseOrWord reads the word at i, as the clause it opens when it opens one.
// A clause whose brace is never closed is an error: the rest of the file
// would be read as its body.
func clauseOrWord(src []byte, i, line int, contracts bool, toks []Tok) (Tok, error) {
	t := word(src, i, line)
	if !contracts || !clauseWords[t.Text] || inExpression(toks, t.Text) {
		return t, nil
	}
	c, ok := readClause(src, i, line, t.Text)
	if !ok {
		return t, nil
	}
	if c.End < 0 {
		return t, fmt.Errorf("line %d: a %s clause opens a brace that is never closed", line, t.Text)
	}
	return c, nil
}

func isWordByte(c byte) bool { return isWordStart(c) || c >= '0' && c <= '9' }

// word reads an identifier, with `r#` before it when it has one.
func word(src []byte, i, line int) Tok {
	if src[i] == 'r' && i+1 < len(src) && src[i+1] == '#' && i+2 < len(src) && isWordStart(src[i+2]) {
		i++
	}
	j := i + 1
	for j < len(src) && isWordByte(src[j]) {
		j++
	}
	return Tok{Kind: Word, Text: string(src[i:j]), End: j, Line: line}
}

func isPrefixed(src []byte, i int, quote string) bool {
	return i+1 < len(src) && string(src[i+1]) == quote
}

// rawPrefix is the prefix of the raw string at i (`r`, `br` or `cr`), with
// any number of hashes after it or none, or "".
func rawPrefix(src []byte, i int) string {
	for _, p := range []string{"br", "cr", "r"} {
		n := i + len(p)
		if !bytes.HasPrefix(src[i:], []byte(p)) || n >= len(src) {
			continue
		}
		if src[n] == '"' || src[n] == '#' && n+1 < len(src) && (src[n+1] == '"' || src[n+1] == '#') {
			return p
		}
	}
	return ""
}

// rawEnd is just past the raw string whose opening quote is at i, closed by
// the quote that follows hashes of them.
func rawEnd(src []byte, i, hashes int) int {
	for j := i + 1; j < len(src); j++ {
		if src[j] != '"' {
			continue
		}
		k := j + 1
		for k < len(src) && k <= j+hashes && src[k] == '#' {
			k++
		}
		if k-1 == j+hashes && (k >= len(src) || src[k] != '#') {
			return k
		}
	}
	return len(src)
}

// quote reads a character literal, or a lifetime where the quote is followed
// by a name and no second quote.
func quote(src []byte, i, line int) Tok {
	if i+2 < len(src) && src[i+1] == '\\' {
		for j := i + 2; j < len(src); j++ {
			if src[j] == '\'' {
				return Tok{Kind: Str, Text: string(src[i : j+1]), End: j + 1, Line: line}
			}
			if src[j] == '\n' {
				break
			}
		}
	}
	r, size := utf8.DecodeRune(src[i+1:])
	if i+1+size < len(src) && src[i+1+size] == '\'' && r != utf8.RuneError {
		return Tok{Kind: Str, Text: string(src[i : i+2+size]), End: i + 2 + size, Line: line}
	}
	j := i + 1
	for j < len(src) && isWordByte(src[j]) {
		j++
	}
	return Tok{Kind: Life, Text: string(src[i:j]), End: j, Line: line}
}

// number reads a literal: digits in any base, `_`, an exponent and a suffix.
// A dot is part of it only before another digit, so `1..2` and `1.max(2)`
// are not numbers followed by nothing.
func number(src []byte, i, line int) Tok {
	j := i
	for j < len(src) {
		c := src[j]
		if isWordByte(c) {
			j++
		} else if c == '.' && j+1 < len(src) && src[j+1] >= '0' && src[j+1] <= '9' {
			j += 2
		} else if (c == '+' || c == '-') && j > i && (src[j-1] == 'e' || src[j-1] == 'E') {
			j++
		} else {
			break
		}
	}
	return Tok{Kind: Num, Text: string(src[i:j]), End: j, Line: line}
}

var puncts = []string{
	"...", "..=", "<<=", ">>=", "..", "->", "=>", "::", "==", "!=", "<=", ">=", "&&", "||", "<<", ">>",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=",
}

func punct(src []byte, i int) string {
	for _, p := range puncts {
		if bytes.HasPrefix(src[i:], []byte(p)) {
			return p
		}
	}
	return string(src[i : i+1])
}

// expression is what stands before a name when the name is a value and not
// a clause: `if spec {`, `match ghost {`, `x.spec {`, `-> spec {`. A clause
// follows a signature, another clause or the end of a `where`, and each of
// those ends in a name, a `)`, a `>` or a `]`.
var expression = map[string]bool{
	"if": true, "else": true, "while": true, "until": true, "for": true, "loop": true, "match": true,
	"guard": true, "return": true, "in": true, "as": true, "=>": true, "=": true, ".": true, "->": true,
	"&&": true, "||": true, "!": true, "?": true, "==": true, "!=": true, "<": true, "<<": true,
}

// inExpression says whether the token before word is one a clause never
// follows. A ghost member stands where a field stands, after `{` or `,`, so
// a comma and a colon bar every clause but that one.
func inExpression(toks []Tok, word string) bool {
	if len(toks) == 0 {
		return false
	}
	last := toks[len(toks)-1]
	if last.Kind == Clause {
		return false
	}
	if word == "ghost" {
		return expression[last.Text]
	}
	return expression[last.Text] || last.Text == "," || last.Text == ":"
}

// readClause reads the clause that opens with word at i. It answers ok false
// when the text is not a clause after all: the word is a name and what
// follows it is not a brace. A clause whose brace is never closed comes back
// with End -1, so the caller names the line.
func readClause(src []byte, i, line int, word string) (Tok, bool) {
	t := Tok{Kind: Clause, Word: word, Line: line, Pos: i}
	j := i + len(word)
	if (word == "requires" || word == "ensures") && j < len(src) && src[j] == '*' {
		t.Star, j = true, j+1
	}
	j = spaces(src, j)
	switch {
	case word == "prove":
		if j >= len(src) || src[j] != '!' {
			return t, false
		}
		j = spaces(src, j+1)
	case word == "ghost":
		var ok bool
		if j, ok = ghostHead(src, &t, j); !ok && (t.Name != "" || t.End != 0 || j >= len(src) || src[j] != '{') {
			return t, false
		}
		// With no name, `ghost { from .. use .. }` brings names to every
		// clause of what it stands in, and is a clause of its own.
	default:
		// A clause may carry a name: `ensures sum { .. }`, `requires io { .. }`,
		// `always io { .. }` and `spec rows { .. }`.
		if n, k := name(src, j); n != "" {
			if word == "spec" && n != "rows" {
				return t, false
			}
			t.Name, j = n, spaces(src, k)
		} else if word == "always" {
			return t, false
		}
	}
	if j >= len(src) || src[j] != '{' {
		return t, false
	}
	k := AnttEnd(src, j)
	if k < 0 {
		t.End = -1
		return t, true
	}
	t.Text, t.End = string(src[j+1:k]), k+1
	return t, true
}

// ghostHead reads what stands between `ghost` and a member's value: its
// name, and its type when it has one. A member is `ghost NAME = { VALUE }`,
// `ghost NAME : TYPE = { VALUE }`, `ghost NAME : { TYPE } = { VALUE }`, or a
// parameter's or a field's `ghost NAME : { TYPE }` with no value; the last
// has its type for text, and comes back with End set.
func ghostHead(src []byte, t *Tok, j int) (int, bool) {
	n, k := name(src, j)
	if n == "" {
		return j, false
	}
	t.Name, j = n, spaces(src, k)
	if j >= len(src) || src[j] != ':' && src[j] != '=' {
		return j, false
	}
	if src[j] == '=' {
		return spaces(src, j+1), true
	}
	j = spaces(src, j+1)
	if j >= len(src) {
		return j, false
	}
	if src[j] != '{' {
		k = typeEnd(src, j)
		t.Type = string(src[j:k])
	} else if k = AnttEnd(src, j); k >= 0 {
		t.Type = string(src[j+1 : k])
		k++
	} else {
		t.End = -1
		return j, true
	}
	if rest := spaces(src, k); rest < len(src) && src[rest] == '=' {
		return spaces(src, rest+1), true
	}
	t.Text, t.End = t.Type, k
	return j, true
}

// spaces is the first offset at or after i that is not a space or a tab. A
// newline ends the look: a clause opens its brace on its own line.
func spaces(src []byte, i int) int {
	for i < len(src) && (src[i] == ' ' || src[i] == '\t') {
		i++
	}
	return i
}

// name reads one word of AnTT or Rust at i, or "".
func name(src []byte, i int) (string, int) {
	j := i
	for j < len(src) && !bytes.ContainsAny(src[j:j+1], " \t\r\n{}():;=,*\"'#[]<>&|!+-") {
		j++
	}
	if j == i {
		return "", i
	}
	return string(src[i:j]), j
}

// typeEnd is where a ghost member's type ends: the `=` that begins its
// value, outside any braces.
func typeEnd(src []byte, i int) int {
	depth := 0
	for j := i; j < len(src); j++ {
		switch src[j] {
		case '{', '(', '[':
			depth++
		case '}', ')', ']':
			depth--
		case '=':
			if depth == 0 {
				return j
			}
		case '\n':
			if depth == 0 {
				return j
			}
		}
	}
	return len(src)
}

// ErrUnpaired is what a file says whose brackets do not pair.
var ErrUnpaired = errors.New("unpaired bracket")

// Squeeze returns text with each run of whitespace as one space, and none at
// either end: how a signature is printed on one line.
func Squeeze(src []byte) string {
	return string(bytes.Join(bytes.Fields(src), []byte{' '}))
}
