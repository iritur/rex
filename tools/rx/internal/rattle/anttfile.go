// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"bytes"
	"strings"
)

// An Antt is one `.antt` file, read as text: what it imports and what it
// declares. A clause means nothing by itself; its names are what `specs/`
// defines them to be, and a person who reads a contract reads those.
type Antt struct {
	Path    string
	Self    string   // the module the file says it is, as `mod proofs ⦃..⦄ where` names it
	Mods    []string // the modules it declares in files of their own, as `pub mod File` does
	Imports []Import
	Decls   []*Decl
}

// An Import brings names from another module into this one.
type Import struct {
	Line   int
	Path   string            // the module they come from
	Names  map[string]string // each name here -> the name there, or "" for a module
	Module bool              // `use PATH [as x]`, which brings the module itself
	Pub    bool              // `pub from`, which gives the names on
}

// A Decl is one declaration: a definition with the clauses that define it, a
// type with its constructors, an axiom or a ruleset.
type Decl struct {
	Name         string
	Kind         string // def, abbrev, data, record, axiom, ruleset, pattern, syntax, instance
	Line         int    // where the declaration itself starts
	End          int    // its last line
	Text         string // as written, with the comment above it and without the next one's
	Constructors []string
}

var anttModifiers = map[string]bool{
	"pub": true, "opaque": true, "unfoldable": true, "unfolded": true,
	"private": true, "sealed": true, "total": true,
}

var anttKinds = map[string]bool{
	"data": true, "record": true, "axiom": true, "ruleset": true, "pattern": true, "syntax": true, "instance": true,
	"abbrev": true,
}

// ReadAntt reads the imports and the declarations of an `.antt` file.
//
// The file is read a line at a time. A line at the left margin begins
// something — an import, a module or a declaration — unless its first word is
// the name of the declaration above it, which is one of that declaration's
// clauses. Inside `mod _ ⦃..⦄ where`, and inside `mutual`, the left margin
// is the indent of the first line below. The comment above a line, with no
// blank line between, is the line's own.
func ReadAntt(src []byte, file string) *Antt {
	a := &Antt{Path: file}
	raw := bytes.Split(src, []byte{'\n'})
	code := bytes.Split(Blank(src), []byte{'\n'})
	blank := func(lines [][]byte, n int) bool { return len(bytes.TrimSpace(lines[n])) == 0 }

	// What each line that begins something begins.
	const (
		declared = iota
		imported
		alone
	)
	type beginning struct{ n, what int }
	var starts []beginning
	floor, pending, previous := 0, false, ""
	for n := range raw {
		if blank(code, n) {
			continue
		}
		indent := len(code[n]) - len(bytes.TrimLeft(code[n], " "))
		if pending {
			floor, pending = indent, false
		}
		if floor > 0 && indent == 0 {
			floor = 0 // the section ended
		}
		if indent != floor {
			continue
		}
		ws := Words(code[n])
		if len(ws) == 0 || isClose(ws[0]) {
			continue
		}
		first, k := ws[0], 0
		if first == "pub" && len(ws) > 1 {
			first, k = ws[1], 1
		}
		switch {
		case first == "from" || first == "use":
			starts = append(starts, beginning{n, imported})
			previous = ""
		case first == "mod" && k+1 < len(ws):
			name := ws[k+1]
			if strings.Contains(string(code[n]), "where") {
				if name == "_" {
					pending = true // a section: its members are the indented lines below
				} else {
					a.Self = name
				}
			} else {
				a.Mods = append(a.Mods, name)
			}
			starts = append(starts, beginning{n, alone})
			previous = ""
		case first == "mutual":
			pending = true
			starts = append(starts, beginning{n, alone})
			previous = ""
		case first == "unfolding" || first == "end" || first == "where":
			previous = "" // it belongs to the declaration it stands under
		case first == "infixl" || first == "infixr" || first == "infix" || first == "open" || first == "postulate":
			starts = append(starts, beginning{n, alone})
			previous = ""
		default:
			name, kind := declHead(ws[k:])
			if name == previous {
				continue // a clause of the declaration above
			}
			previous = name
			a.Decls = append(a.Decls, &Decl{Name: name, Kind: kind, Line: n + 1})
			starts = append(starts, beginning{n, declared})
		}
	}

	// The extent of each: the comment above the next beginning is the next
	// one's, and a blank line is nobody's.
	own := func(k int) int {
		n := starts[k].n
		for m := n - 1; m >= 0 && !blank(raw, m) && blank(code, m); m-- {
			n = m
		}
		return n
	}
	decls := a.Decls
	a.Decls = nil
	for k, s := range starts {
		from, to, until := own(k), len(raw), len(raw)
		if k+1 < len(starts) {
			to, until = own(k+1), starts[k+1].n
		}
		for to > from && blank(raw, to-1) {
			to--
		}
		switch s.what {
		case imported:
			if im, ok := readImport(Squeeze(bytes.Join(code[s.n:until], []byte{' '})), s.n+1); ok {
				a.Imports = append(a.Imports, im)
			}
		case declared:
			d := decls[0]
			decls = decls[1:]
			d.End, d.Text = to, dedent(raw[from:to])
			for n := s.n + 1; n < to; n++ {
				l := code[n]
				if blank(code, n) || len(l) == len(bytes.TrimLeft(l, " ")) {
					continue
				}
				name := strings.TrimSpace(string(raw[n]))
				if i := strings.IndexAny(name, ":⦃({"); i > 0 {
					name = strings.TrimSpace(name[:i])
				}
				d.Constructors = append(d.Constructors, name)
			}
			a.Decls = append(a.Decls, d)
		}
	}
	return a
}

// dedent is the lines of a declaration as one text, without the comment of
// the next one and without the indent the declaration's section gives it.
func dedent(lines [][]byte) string {
	floor := -1
	for _, l := range lines {
		if len(bytes.TrimSpace(l)) == 0 {
			continue
		}
		n := len(l) - len(bytes.TrimLeft(l, " "))
		if floor < 0 || n < floor {
			floor = n
		}
	}
	for i, l := range lines {
		if floor > 0 && len(l) >= floor {
			lines[i] = l[floor:]
		}
	}
	return strings.TrimRight(string(bytes.Join(lines, []byte{'\n'})), "\n")
}

// declHead names a declaration and says what kind it is, from the words of
// its first line: `abbrev pub larger`, `data List`, `pub held`.
func declHead(ws []string) (name, kind string) {
	k := 0
	for k < len(ws) && (anttModifiers[ws[k]] || anttKinds[ws[k]] && kind == "") {
		if anttKinds[ws[k]] {
			kind = ws[k]
		}
		k++
	}
	if k < len(ws) {
		name = ws[k]
	}
	if kind == "" {
		kind = "def"
	}
	return name, kind
}

// readImport reads `from PATH [levels] [terms] use a, b as c` or
// `use PATH [levels] [terms] as x`. What the path takes — its levels, in
// braces, and its terms — stands between it and the `use` or the `as`.
func readImport(text string, line int) (Import, bool) {
	ws := Words([]byte(text))
	im := Import{Line: line, Names: map[string]string{}}
	k := 0
	if k < len(ws) && ws[k] == "pub" {
		im.Pub, k = true, k+1
	}
	if k >= len(ws) || ws[k] != "from" && ws[k] != "use" {
		return im, false
	}
	how, k := ws[k], k+1
	if k >= len(ws) {
		return im, false
	}
	im.Path, k = ws[k], k+1
	if how == "use" {
		for ; k < len(ws) && ws[k] != "as"; k++ {
		}
		im.Module = true
		switch {
		case k+1 < len(ws) && ws[k] == "as":
			im.Names[ws[k+1]] = ""
		case strings.Contains(im.Path, "."):
			im.Names[im.Path[strings.LastIndexByte(im.Path, '.')+1:]] = ""
		default:
			im.Names[im.Path] = ""
		}
		return im, true
	}
	for ; k < len(ws) && ws[k] != "use"; k++ {
	}
	if k >= len(ws) {
		return im, false
	}
	a := k + 1
	for j := a; j <= len(ws); j++ {
		if j != len(ws) && ws[j] != "," {
			continue
		}
		switch piece := ws[a:j]; {
		case len(piece) == 1:
			im.Names[piece[0]] = piece[0]
		case len(piece) == 3 && piece[1] == "as":
			im.Names[piece[2]] = piece[0]
		}
		a = j + 1
	}
	return im, true
}

// ReadImports reads the imports of AnTT text: a `.ghost { .. }` block of a
// `.rt` file, which holds exactly one.
func ReadImports(text string) []Import {
	if im, ok := readImport(text, 0); ok {
		return []Import{im}
	}
	return nil
}
