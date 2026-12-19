// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package port is the map from F to rex. It reads F's workspace, measures each
// crate, says what in F a port to Rattle cannot carry over unchanged, and
// records which F crate each rex crate is the twin of.
//
// A crate's route says how it is ported:
//
//   - dialect: safe F code, which enters as `.rs` in Rattle's Rust dialect
//   - rattle: needs `unsafe`, with hand proofs or contracts from the start
//   - entry: holds privileged machine code and needs the trusted entry layer
//   - host: a userspace program (bench, sim), ported as a Rattle program on
//     the Linux target
//   - replaced: not ported, because something else does its job (xtask is
//     Go and Bazel)
//   - deferred: deliberately not ported yet
//
// Status says how far the twin is.
package port

import (
	"bytes"
	"cmp"
	"slices"
	"strconv"
	"strings"

	"example.invalid/rex/tools/rx/internal/syntax"
)

// The constructs the survey counts, spelled as its table spells them.
const (
	ConstructUnsafe       = "unsafe"
	ConstructAsm          = "asm!"
	ConstructGlobalAsm    = "global_asm!"
	ConstructCoreArch     = "core::arch"
	ConstructStaticMut    = "static mut"
	ConstructUnion        = "union"
	ConstructReprPacked   = "repr(packed)"
	ConstructExternC      = `extern "C"`
	ConstructExternSystem = `extern "system"`
	ConstructLink         = "#[link("
	ConstructVolatile     = "volatile"
	ConstructIncludeBytes = "include_bytes!"
	ConstructReprC        = "repr(C"
	ConstructFloat        = "float"
	ConstructUnorderedMap = "unordered map"
	ConstructLayoutAssert = "layout assertion"
)

// Hit is one construct at one line of one file.
type Hit struct {
	Construct string // the table's left column, spelled exactly as there
	Line      int    // 1-based
}

// ScanRust reports every construct of the table that a Rust source holds.
// path decides the lexical family (pass the file's real path). A path outside
// the Rust family scans to nothing: its code view is the file itself, and
// prose would count as code.
func ScanRust(path string, src []byte) []Hit {
	if syntax.KindOf(path) != syntax.Rust {
		return nil
	}
	s := scan{src: src, code: syntax.Code(path, src), line: 1}
	s.run()
	return s.hits
}

// Summary is a scan folded into counts, per construct, and a class.
type Summary struct {
	Construct map[string]int // construct -> number of hits
	Lines     int            // source lines
	Class     Class
}

// Class is the survey's letter for how hard a crate is to port.
type Class int

const (
	Safe       Class = iota // A: no `unsafe` at all
	Unsafe                  // B: `unsafe`, but no inline assembly and no `core::arch`
	Privileged              // C: `asm!`, `global_asm!` or `core::arch`
)

func (c Class) String() string {
	switch c {
	case Safe:
		return "A"
	case Unsafe:
		return "B"
	case Privileged:
		return "C"
	}
	return "Class(" + strconv.Itoa(int(c)) + ")"
}

// Summarize folds hits into a Summary of a file or crate with `lines` lines.
// The class follows the survey's rule: C for inline assembly or `core::arch`,
// B for `unsafe` without them, A otherwise.
func Summarize(hits []Hit, lines int) Summary {
	s := Summary{Construct: map[string]int{}, Lines: lines, Class: Safe}
	for _, h := range hits {
		s.Construct[h.Construct]++
		if h.Construct == ConstructAsm || h.Construct == ConstructGlobalAsm || h.Construct == ConstructCoreArch {
			s.Class = Privileged
		} else if h.Construct == ConstructUnsafe && s.Class < Unsafe {
			s.Class = Unsafe
		}
	}
	return s
}

// Max returns the harder of two classes.
func Max(a, b Class) Class {
	if a > b {
		return a
	}
	return b
}

// top returns the n constructs with the most hits, largest first and by name
// among equals, each as "name=count".
func top(s Summary, n int) []string {
	keys := make([]string, 0, len(s.Construct))
	for k := range s.Construct {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int {
		if c := cmp.Compare(s.Construct[b], s.Construct[a]); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
	n = max(0, min(n, len(keys)))
	out := make([]string, 0, n)
	for _, k := range keys[:n] {
		out = append(out, k+"="+strconv.Itoa(s.Construct[k]))
	}
	return out
}

// scan reads the code view of one file from left to right, a word or a `#`
// at a time. Hits are added at increasing offsets, which is what lets a line
// be counted from where the last one stopped.
type scan struct {
	src  []byte // the file
	code []byte // its code view: the same positions, and no prose
	hits []Hit
	line int // the line at offset upto
	upto int
}

func (s *scan) add(construct string, off int) {
	s.line += bytes.Count(s.src[s.upto:off], []byte{'\n'})
	s.upto = off
	s.hits = append(s.hits, Hit{Construct: construct, Line: s.line})
}

func (s *scan) run() {
	code := s.code
	for i := 0; i < len(code); {
		switch c := code[i]; {
		case isStart(c) && (i == 0 || !isIdent(code[i-1])):
			j := i + 1
			for j < len(code) && isIdent(code[j]) {
				j++
			}
			s.word(string(code[i:j]), i, j)
			i = j
		case c == '#':
			if _, ok := match(code, i+1, "[", "link", "("); ok {
				s.add(ConstructLink, i)
			}
			i++
		default:
			i++
		}
	}
}

// word classifies the identifier that starts at i and ends at j.
func (s *scan) word(w string, i, j int) {
	code := s.code
	switch w {
	case "unsafe":
		// An attribute is not a block: `#[unsafe(no_mangle)]` says nothing
		// about safety, and F's first counter took it for a block.
		if k := skipSpace(code, j); k < len(code) && (code[k] == '{' || anyWord(code, k, "fn", "impl", "trait", "extern")) {
			s.add(ConstructUnsafe, i)
		}
	case "asm":
		if _, ok := match(code, j, "!"); ok {
			s.add(ConstructAsm, i)
		}
	case "global_asm":
		if _, ok := match(code, j, "!"); ok {
			s.add(ConstructGlobalAsm, i)
		}
	case "core":
		if end, ok := match(code, j, "::", "arch"); ok && (end == len(code) || !isIdent(code[end])) {
			s.add(ConstructCoreArch, i)
		}
	case "static":
		// `&'static mut T` is a lifetime and a reference, not a static.
		if (i == 0 || code[i-1] != '\'') && hasWord(code, skipSpace(code, j), "mut") {
			s.add(ConstructStaticMut, i)
		}
	case "union":
		// `union` is a word a plain binding may still carry, so only an item
		// counts.
		if k := skipSpace(code, j); k < len(code) && isStart(code[k]) && s.atItem(i) {
			s.add(ConstructUnion, i)
		}
	case "repr":
		if open := skipSpace(code, j); open < len(code) && code[open] == '(' {
			args := string(code[open+1 : closeParen(code, open)])
			if hasWordIn(args, "packed") {
				s.add(ConstructReprPacked, i)
			}
			if hasWordIn(args, "C") {
				s.add(ConstructReprC, i)
			}
		}
	case "extern":
		s.foreignAbi(i, j)
	case "read_volatile", "write_volatile":
		s.add(ConstructVolatile, i)
	case "volatile":
		if i >= 2 && code[i-1] == ':' && code[i-2] == ':' {
			s.add(ConstructVolatile, i)
		}
	case "include_bytes":
		if _, ok := match(code, j, "!"); ok {
			s.add(ConstructIncludeBytes, i)
		}
	case "f32", "f64":
		s.add(ConstructFloat, i)
	case "HashMap", "HashSet":
		s.add(ConstructUnorderedMap, i)
	case "const":
		if _, ok := match(code, j, "_", ":", "(", ")", "=", "assert", "!"); ok {
			s.add(ConstructLayoutAssert, i)
		}
	}
}

// foreignAbi counts an `extern` block or function behind a string literal.
// The code view keeps the quotes and blanks what is between them, so the
// literal is read from the file; and only the two ABIs the table names count.
func (s *scan) foreignAbi(i, end int) {
	code := s.code
	open := skipSpace(code, end)
	if open >= len(code) || code[open] != '"' {
		return
	}
	close := bytes.IndexByte(code[open+1:], '"')
	if close < 0 {
		return
	}
	close += open + 1
	// `extern "C" unsafe fn` is the older order of the same function.
	after := skipSpace(code, close+1)
	if hasWord(code, after, "unsafe") {
		after = skipSpace(code, after+6)
	}
	if after >= len(code) || (code[after] != '{' && !hasWord(code, after, "fn")) {
		return
	}
	switch string(s.src[open+1 : close]) {
	case "C":
		s.add(ConstructExternC, i)
	case "system":
		s.add(ConstructExternSystem, i)
	}
}

// atItem says whether i begins an item: the rest of its line holds no more
// than indentation and `pub`.
func (s *scan) atItem(i int) bool {
	code := s.code
	k := i
	for k > 0 && code[k-1] != '\n' {
		k--
	}
	k = skipBlank(code, k)
	if k == i {
		return true
	}
	if !hasWord(code, k, "pub") {
		return false
	}
	k = skipBlank(code, k+3)
	if k < len(code) && code[k] == '(' {
		for k < len(code) && code[k] != ')' {
			k++
		}
		k = skipBlank(code, k+1)
	}
	return k == i
}

// match says whether the words and punctuation of pat follow i, each after
// whitespace only, and returns the offset after the last. A word matches whole.
func match(code []byte, i int, pat ...string) (int, bool) {
	for _, p := range pat {
		i = skipSpace(code, i)
		if i >= len(code) {
			return 0, false
		}
		if isStart(p[0]) && !hasWord(code, i, p) {
			return 0, false
		}
		if !isStart(p[0]) && !bytes.HasPrefix(code[i:], []byte(p)) {
			return 0, false
		}
		i += len(p)
	}
	return i, true
}

func anyWord(code []byte, i int, words ...string) bool {
	for _, w := range words {
		if hasWord(code, i, w) {
			return true
		}
	}
	return false
}

// hasWord says whether w is the whole word at i.
func hasWord(code []byte, i int, w string) bool {
	if !bytes.HasPrefix(code[i:], []byte(w)) {
		return false
	}
	end := i + len(w)
	return end == len(code) || !isIdent(code[end])
}

// hasWordIn says whether text holds w as a whole word.
func hasWordIn(text, w string) bool {
	for i := 0; i < len(text); {
		if !isStart(text[i]) || i > 0 && isIdent(text[i-1]) {
			i++
			continue
		}
		j := i
		for j < len(text) && isIdent(text[j]) {
			j++
		}
		if text[i:j] == w {
			return true
		}
		i = j
	}
	return false
}

// closeParen returns the offset of the parenthesis that closes the one at
// open, or the end of the file when none does.
func closeParen(code []byte, open int) int {
	depth := 0
	for i := open; i < len(code); i++ {
		switch code[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return len(code)
}

func skipSpace(code []byte, i int) int {
	for i < len(code) && isSpace(code[i]) {
		i++
	}
	return i
}

func skipBlank(code []byte, i int) int {
	for i < len(code) && (code[i] == ' ' || code[i] == '\t') {
		i++
	}
	return i
}

func isSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}

// isStart says whether c may begin an identifier; a byte of a multi-byte
// character may, since Rust's identifiers are Unicode.
func isStart(c byte) bool {
	return c == '_' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func isIdent(c byte) bool {
	return isStart(c) || c >= '0' && c <= '9'
}
