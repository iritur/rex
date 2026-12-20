// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// File is one `.rt` or `.rs` file, read into its items.
type File struct {
	Path string
	Src  []byte
	toks []Tok
	end  []int // for each token that opens a bracket, the index of the one that closes it

	Attrs    []string        // the inner attributes of the file, as `#![total]`
	Imports  []Tok           // `ghost { .. };` at the file's own level
	Fns      []*Fn           // every function, declared or written, in the order of the file
	Types    []*Type         // every struct, enum and trait
	Consts   []*Const        // every constant and static
	Impls    []*Impl         // every impl block
	Ghosts   []*Ghost        // every ghost member: a model, an invariant, a trait's member
	Macros   []*Macro        // the macros whose rules write contracts
	Mods     map[string]bool // the path of each module the file declares, and whether it is `pub`
	Uses     []*Use          // every `use`, with what a `pub use` gives
	Internal int             // the clauses inside function bodies: closures' contracts, proved against their callers
}

// Parse reads the items of a source file. mods is where the file stands among
// the crate's modules, from its root: `lib.rt` is nowhere, and `a/b.rt` is
// `a::b`. A file whose text cannot be read is an error that names the place.
func Parse(src []byte, file string, mods []string) (*File, error) {
	toks, err := Lex(src, path.Ext(file) == ".rt")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	f := &File{Path: file, Src: src, toks: toks, Mods: map[string]bool{}}
	if err := f.pair(); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	root := &block{}
	p := &parser{f: f}
	p.walk(0, len(toks), mods, scope{}, root)
	f.Imports = root.imports
	// A `ghost { .. };` serves the whole file, module, trait or impl it is
	// in, so a function sees every one of the blocks it stands in.
	for _, fn := range f.Fns {
		for b := fn.block; b != nil; b = b.parent {
			fn.Imports = append(fn.Imports, b.imports...)
		}
	}
	for _, m := range f.Macros {
		for i, t := range toks {
			if t.Kind == Word && t.Text == m.Name && p.is(i+1, "!") {
				m.Calls++
			}
		}
	}
	return f, nil
}

var openers = map[string]bool{"(": true, "[": true, "{": true}
var pairs = map[string]string{"(": ")", "[": "]", "{": "}"}

func (f *File) pair() error {
	f.end = make([]int, len(f.toks))
	var stack []int
	for i, t := range f.toks {
		if t.Kind != Punct {
			continue
		}
		if openers[t.Text] {
			stack = append(stack, i)
		} else if len(stack) > 0 && pairs[f.toks[stack[len(stack)-1]].Text] == t.Text {
			f.end[stack[len(stack)-1]] = i
			stack = stack[:len(stack)-1]
		} else if t.Text == ")" || t.Text == "]" || t.Text == "}" {
			return fmt.Errorf("line %d: %w: `%s`", t.Line, ErrUnpaired, t.Text)
		}
	}
	if len(stack) > 0 {
		return fmt.Errorf("line %d: %w: `%s` is never closed", f.toks[stack[len(stack)-1]].Line, ErrUnpaired, f.toks[stack[len(stack)-1]].Text)
	}
	return nil
}

// A block is one scope a `ghost { .. };` can serve: the file, a module, a
// trait, an impl or a function's body.
type block struct {
	parent  *block
	imports []Tok
}

// A scope is what an item stands in.
type scope struct {
	owner   string // the type an impl is for, or the trait a declared method belongs to
	header  string // the impl's name as the prover writes it: `impl-Tally`
	trait   string // the trait, in an impl of one
	inTrait bool
	public  bool
	foreign string
	test    bool
}

// modifiers may stand before an item's keyword and are part of it. A word
// that is not one of these, between two items, is the item's keyword.
var modifiers = map[string]bool{
	"pub": true, "default": true, "unsafe": true, "const": true, "async": true, "extern": true, "safe": true,
}

type parser struct {
	f *File
}

func (p *parser) is(i int, text string) bool {
	return i >= 0 && i < len(p.f.toks) && (p.f.toks[i].Kind == Word || p.f.toks[i].Kind == Punct) && p.f.toks[i].Text == text
}

// text is what stands between two tokens, on one line.
func (p *parser) text(a, b int) string {
	if a >= b {
		return ""
	}
	return Squeeze(p.f.Src[p.f.toks[a].Pos:p.f.toks[b-1].End])
}

// names are the identifiers between two tokens, each once.
func (p *parser) names(a, b int) []string {
	var out []string
	for _, t := range p.f.toks[a:b] {
		if t.Kind != Word || modifiers[t.Text] || t.Text == "fn" || t.Text == "where" || t.Text == "dyn" || t.Text == "mut" || slices.Contains(out, t.Text) {
			continue
		}
		out = append(out, t.Text)
	}
	return out
}

// headerEnd is the first `{` or `;` after i that is outside every bracket
// and every generic argument, or b.
func (p *parser) headerEnd(i, b int) int {
	angle := 0
	for ; i < b; i++ {
		t := p.f.toks[i]
		if t.Kind != Punct {
			continue
		}
		switch t.Text {
		case ";":
			return i
		case "{":
			if angle <= 0 {
				return i
			}
		case "(", "[":
		case "<":
			angle++
		case ">>":
			angle -= 2
		case ">":
			angle--
		}
		if angle < 0 {
			angle = 0
		}
		if openers[t.Text] {
			if e := p.f.end[i]; e > i && e < b {
				i = e
			} else {
				return b
			}
		}
	}
	return b
}

// semicolon is the first `;` after i that is outside every bracket, or b.
func (p *parser) semicolon(i, b int) int {
	for ; i < b; i++ {
		if p.is(i, ";") {
			return i
		}
		if p.f.toks[i].Kind == Punct && openers[p.f.toks[i].Text] {
			if e := p.f.end[i]; e > i && e < b {
				i = e
			}
		}
	}
	return b
}

// walk reads the items between two tokens. start is where the current item
// begins, after the last `;`, brace or attribute; attrs are the attributes
// read since then.
func (p *parser) walk(a, b int, mods []string, sc scope, blk *block) {
	toks := p.f.toks
	start, attrs := a, []string(nil)
	for i := a; i < b; {
		t := toks[i]
		switch {
		case t.Kind == Punct && t.Text == "#" && (p.is(i+1, "[") || p.is(i+1, "!") && p.is(i+2, "[")):
			inner, o := p.is(i+1, "!"), i+1
			if inner {
				o++
			}
			if c := p.f.end[o]; c > o && c < b {
				if inner && blk.parent == nil && sc.owner == "" {
					p.f.Attrs = append(p.f.Attrs, p.text(o+1, c))
				} else {
					attrs = append(attrs, p.text(o+1, c))
				}
				start, i = c+1, c+1
				continue
			}
			i++
		case t.Kind == Clause:
			switch {
			case t.Word == "ghost" && t.Name == "":
				blk.imports = append(blk.imports, toks[i])
			case t.Word == "ghost":
				p.f.Ghosts = append(p.f.Ghosts, &Ghost{Tok: t, Owner: sc.owner, Trait: sc.trait, InTrait: sc.inTrait, Mods: mods})
			default:
				p.f.Internal++
			}
			i++
		case t.Kind == Punct && (t.Text == ";" || t.Text == "{" || t.Text == "}"):
			start, attrs, i = i+1, nil, i+1
		case t.Kind != Word:
			i++
		default:
			if after := p.item(i, b, start, attrs, mods, sc, blk); after >= 0 {
				i, start, attrs = after, after, nil
			} else {
				i++
			}
		}
	}
}

// item reads the item whose keyword is at i, and says where it ends, or -1
// when the word begins no item.
func (p *parser) item(i, b, start int, attrs []string, mods []string, sc scope, blk *block) int {
	toks := p.f.toks
	pub, foreign := false, sc.foreign
	for j := start; j < i; j++ {
		switch {
		case p.is(j, "pub"):
			pub = !p.is(j+1, "(") // `pub(crate)` is not public
		case toks[j].Kind == Str:
			foreign = strings.Trim(toks[j].Text, `"`)
		case !modifiers[toks[j].Text]:
			return -1
		}
	}
	test := sc.test || contains(attrs, "test", "cfg(test")
	if slices.Contains([]string{"fn", "mod", "struct", "enum", "trait", "union", "type"}, toks[i].Text) && (i+1 >= b || toks[i+1].Kind != Word) {
		return -1
	}
	switch toks[i].Text {
	case "fn":
		return p.function(i, b, start, attrs, pub, test, foreign, mods, sc, blk)
	case "mod":
		return p.module(i, b, pub, test, mods, blk)
	case "struct", "enum", "trait", "union":
		return p.typ(i, b, attrs, pub, test, mods, blk)
	case "const", "static":
		return p.constant(i, b, start, attrs, pub, test, mods, sc)
	case "impl":
		return p.impl(i, b, test, mods, blk)
	case "extern":
		// A block of foreign declarations, which are read as functions without
		// bodies and with the block's ABI.
		o, abi := i+1, "C"
		if o < b && toks[o].Kind == Str {
			abi, o = strings.Trim(toks[o].Text, `"`), o+1
		}
		if !p.is(o, "{") {
			return -1
		}
		body := p.f.end[o]
		p.walk(o+1, body, mods, scope{test: test, foreign: abi}, &block{parent: blk})
		return body + 1
	case "macro_rules":
		return p.macro(i, b)
	case "use":
		return p.use(i, b, pub)
	case "type":
		return p.semicolon(i, b) + 1
	}
	return -1
}

// contains says whether any attribute begins with one of these.
func contains(attrs []string, heads ...string) bool {
	for _, a := range attrs {
		for _, h := range heads {
			if strings.HasPrefix(a, h) {
				return true
			}
		}
	}
	return false
}

// ---- functions ---------------------------------------------------------------

// A Param is one parameter of a function.
type Param struct {
	Name   string
	Type   string
	MutRef bool // `&mut`: the function can change what it points to
}

// An Fn is a function: declared, written or foreign, with its contract.
type Fn struct {
	Name      string
	Path      string // as a person writes it: `m::Owner::name`
	Prover    string // as the prover writes it: `m-impl-Owner-name`
	Mods      []string
	Owner     string // the type of the impl, or the trait a declared method belongs to
	Trait     string // the trait, in an impl of one
	InTrait   bool
	Line      int
	Signature string // from the first modifier to the last bound, its clauses left out
	Clauses   []Tok
	Params    []Param
	Result    string
	Attrs     []string
	Imports   []Tok
	Public    bool
	Foreign   string
	Test      bool
	Unsafe    bool
	Async     bool
	Const     bool
	Words     []string // the names in its signature, each once
	Body      bool
	block     *block
}

// Of returns the function's clauses of one word: `requires`, `ensures`,
// `always`, `total_if`, `panics_only_if`, `canceled`, `spec` or `ghost`.
func (fn *Fn) Of(word string) []Tok {
	var out []Tok
	for _, c := range fn.Clauses {
		if c.Word == word {
			out = append(out, c)
		}
	}
	return out
}

// Contracted says whether the function has a contract of its own: any clause
// that is neither a ghost parameter nor a `prove!`, which is a hint for the
// generated proof and no part of any theorem (Rattle, threat model).
func (fn *Fn) Contracted() bool {
	for _, c := range fn.Clauses {
		if c.Word != "ghost" && c.Word != "prove" {
			return true
		}
	}
	return false
}

func (p *parser) function(i, b, start int, attrs []string, pub, test bool, foreign string, mods []string, sc scope, blk *block) int {
	toks := p.f.toks
	stop := p.headerEnd(i+2, b)
	fn := &Fn{
		Name: toks[i+1].Text, Mods: mods, Owner: sc.owner, Trait: sc.trait, InTrait: sc.inTrait,
		Line: toks[i].Line, Attrs: attrs, Public: pub || sc.public && sc.inTrait, Foreign: foreign,
		Test: test, block: blk,
	}
	for j := start; j < i; j++ {
		switch toks[j].Text {
		case "unsafe":
			fn.Unsafe = true
		case "async":
			fn.Async = true
		case "const":
			fn.Const = true
		}
	}
	sigEnd := stop
	for j := i + 2; j < stop; j++ {
		if toks[j].Kind == Clause {
			if sigEnd == stop {
				sigEnd = j
			}
			fn.Clauses = append(fn.Clauses, toks[j])
		}
	}
	fn.Signature = p.text(start, sigEnd)
	fn.Words = p.names(start, sigEnd)
	p.params(fn, i+2, stop, sigEnd)
	fn.Path = strings.Join(slices.Concat(mods, parts(sc.owner), []string{fn.Name}), "::")
	fn.Prover = strings.Join(slices.Concat(mods, parts(sc.header), []string{fn.Name}), "-")
	p.f.Fns = append(p.f.Fns, fn)
	if stop < b && p.is(stop, "{") {
		body := p.f.end[stop]
		fn.Body = true
		// An item inside a body is private to it, and its clauses are internal.
		p.walk(stop+1, body, append(slices.Clip(mods), fn.Name), scope{test: test, foreign: foreign}, &block{parent: blk})
		return body + 1
	}
	return stop + 1
}

func parts(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

// params reads the parameter list and the result from between `fn NAME` and
// the first clause.
func (p *parser) params(fn *Fn, i, stop, sigEnd int) {
	toks := p.f.toks
	angle, open := 0, -1
	for j := i; j < stop; j++ {
		switch toks[j].Text {
		case "(":
			if angle == 0 {
				open = j
			}
		case "<":
			angle++
		case ">>":
			angle -= 2
		case ">":
			angle--
		}
		if open >= 0 {
			break
		}
	}
	if open < 0 {
		return
	}
	close := p.f.end[open]
	a, angle := open+1, 0
	for j := open + 1; j <= close; j++ {
		switch toks[j].Text {
		case "<":
			angle++
		case ">>":
			angle -= 2
		case ">":
			angle--
		}
		if p.is(j, "(") || p.is(j, "[") {
			if e := p.f.end[j]; e > j && e <= close {
				j = e
			}
		}
		if j == close || p.is(j, ",") && angle <= 0 {
			if param := p.param(a, j); param.Name != "" {
				fn.Params = append(fn.Params, param)
			}
			a = j + 1
		}
	}
	if close+1 < sigEnd && p.is(close+1, "->") {
		end := sigEnd
		for j := close + 2; j < sigEnd; j++ {
			if p.is(j, "where") {
				end = j
			}
		}
		fn.Result = p.text(close+2, end)
	}
}

// param reads one parameter: its name, or the pattern it is bound by, and
// its type.
func (p *parser) param(a, b int) Param {
	toks := p.f.toks
	colon := -1
	angle := 0
	for j := a; j < b; j++ {
		if toks[j].Kind != Punct {
			continue
		}
		switch toks[j].Text {
		case "<":
			angle++
		case ">>":
			angle -= 2
		case ">":
			angle--
		case ":":
			if angle == 0 {
				colon = j
			}
		}
		if openers[toks[j].Text] {
			if e := p.f.end[j]; e > j && e < b {
				j = e
			}
		}
	}
	pr := Param{}
	end, first := b, a // first is where the type begins
	if colon >= 0 {
		end, first = colon, colon+1
	}
	pr.Type = p.text(first, b)
	var names []string
	for _, t := range toks[a:end] {
		if t.Kind == Word && t.Text != "mut" && t.Text != "pin" {
			names = append(names, t.Text)
		}
	}
	if len(names) == 1 {
		pr.Name = names[0]
	} else {
		pr.Name = p.text(a, end)
	}
	// `&mut`, behind any lifetime or `pin`, is what lets a function change what
	// the reference points to.
	if p.is(first, "&") {
		k := first + 1
		for ; k < b && (toks[k].Kind == Life || p.is(k, "pin")); k++ {
		}
		pr.MutRef = p.is(k, "mut")
	}
	return pr
}

// ---- modules, uses -----------------------------------------------------------

func (p *parser) module(i, b int, pub, test bool, mods []string, blk *block) int {
	inside := append(slices.Clip(mods), p.f.toks[i+1].Text)
	key := strings.Join(inside, "::")
	if p.is(i+2, "{") {
		body := p.f.end[i+2]
		p.f.Mods[key] = pub && !test
		p.walk(i+3, body, inside, scope{test: test}, &block{parent: blk})
		return body + 1
	}
	p.f.Mods[key] = pub && !test
	return i + 3
}

// A Use is one `use` line, and what it gives when it is `pub`.
type Use struct {
	Line    int
	Text    string
	Public  bool
	Exports []string // the names a `pub use` gives
	Globs   []string // the modules a `pub use m::*` gives
}

func (p *parser) use(i, b int, pub bool) int {
	c := p.semicolon(i, b)
	u := &Use{Line: p.f.toks[i].Line, Text: p.text(i, c), Public: pub}
	if pub {
		for j := i + 1; j < c; j++ {
			t := p.f.toks[j]
			if t.Kind != Word {
				continue
			}
			switch {
			case p.is(j+1, "as") && j+2 < c:
				u.Exports = append(u.Exports, p.f.toks[j+2].Text)
			case p.is(j+1, "::") && p.is(j+2, "*"):
				u.Globs = append(u.Globs, t.Text)
			case p.is(j+1, ";") || p.is(j+1, ",") || p.is(j+1, "}"):
				if !slices.Contains([]string{"self", "crate", "super"}, t.Text) {
					u.Exports = append(u.Exports, t.Text)
				}
			}
		}
	}
	p.f.Uses = append(p.f.Uses, u)
	return c + 1
}

// ---- types and impls ---------------------------------------------------------

// A Type is a struct, an enum or a trait, with the ghost fields that are its
// invariant.
type Type struct {
	Kind      string
	Name      string
	Mods      []string
	Line      int
	Signature string
	Ghosts    []Tok // the invariant fields of a struct or an enum
	Variants  []string
	Public    bool
	Test      bool
	Attrs     []string
}

func (p *parser) typ(i, b int, attrs []string, pub, test bool, mods []string, blk *block) int {
	toks := p.f.toks
	kind, name := toks[i].Text, toks[i+1].Text
	stop := p.headerEnd(i+2, b)
	ty := &Type{Kind: kind, Name: name, Mods: mods, Line: toks[i].Line, Public: pub, Test: test, Attrs: attrs, Signature: p.text(i, stop)}
	p.f.Types = append(p.f.Types, ty)
	if stop >= b || !p.is(stop, "{") {
		return stop + 1
	}
	body := p.f.end[stop]
	for j := stop + 1; j < body; j++ {
		t := toks[j]
		switch {
		case t.Kind == Punct && openers[t.Text]:
			if e := p.f.end[j]; e > j && e < body {
				j = e
			}
		case t.Kind == Clause && t.Word == "ghost" && t.Name != "":
			ty.Ghosts = append(ty.Ghosts, t)
		case kind == "enum" && t.Kind == Word && (j == stop+1 || p.is(j-1, "{") || p.is(j-1, ",") || p.is(j-1, "]")):
			ty.Variants = append(ty.Variants, t.Text)
		}
	}
	inner := scope{owner: name, test: test, inTrait: kind == "trait", public: pub}
	if kind == "trait" {
		inner.trait = name
	}
	p.walk(stop+1, body, mods, inner, &block{parent: blk})
	return body + 1
}

// An Impl is one impl block: what it is for, and which trait, if any.
type Impl struct {
	Owner     string // the type's name, when the type has one
	Header    string // as the prover writes it: `impl-Score-for-Pair-T`
	Trait     string
	Mods      []string
	Line      int
	Signature string
}

// A Ghost is a ghost member: a model's value, a type's facts, a trait's
// member or an impl's definition of one. It is a claim about the type, and a
// clause that names the type reads through it.
type Ghost struct {
	Tok
	Owner   string
	Trait   string
	InTrait bool
	Mods    []string
}

func (p *parser) impl(i, b int, test bool, mods []string, blk *block) int {
	toks := p.f.toks
	stop := p.headerEnd(i+1, b)
	if stop >= b || !p.is(stop, "{") {
		return stop + 1
	}
	angle, split, where := 0, i, stop
	for j := i + 1; j < stop; j++ {
		switch toks[j].Text {
		case "<":
			angle++
		case ">>":
			angle -= 2
		case ">":
			angle--
		case "for":
			if angle <= 0 && !p.is(j+1, "<") {
				split = j
			}
		case "where":
			if angle <= 0 {
				where = j
			}
		}
	}
	angle, after := 1, i+1
	if p.is(i+1, "<") {
	generics:
		for after = i + 2; after < where; after++ {
			switch toks[after].Text {
			case "<":
				angle++
			case ">>":
				angle -= 2
			case ">":
				angle--
			}
			if angle <= 0 {
				after++
				break generics
			}
		}
	}
	trait := ""
	for j := after; j < split; j++ {
		if toks[j].Kind == Word && !p.is(j+1, "::") {
			trait = toks[j].Text
		}
	}
	var words []string
	owner := ""
	for j := max(split+1, after); j < where; j++ {
		t := toks[j]
		if t.Kind == Life {
			words = append(words, strings.TrimPrefix(t.Text, "'"))
		} else if t.Kind == Word && t.Text != "dyn" && t.Text != "pin" {
			words = append(words, t.Text)
			if owner == "" && t.Text != "mut" && t.Text != "const" {
				owner = t.Text // the type's own name, and not a generic argument's
			}
		}
	}
	if slices.Contains(words, "_") {
		words = slices.DeleteFunc(words, func(w string) bool { return w == "_" || w == "" })
	}
	header := strings.Join(words, "-")
	if trait != "" {
		header = "impl-" + trait + "-for-" + header
	} else {
		header = "impl-" + header
	}
	p.f.Impls = append(p.f.Impls, &Impl{Owner: owner, Header: header, Trait: trait, Mods: mods, Line: toks[i].Line, Signature: p.text(i, stop)})
	body := p.f.end[stop]
	p.walk(stop+1, body, mods, scope{owner: owner, header: header, trait: trait, test: test}, &block{parent: blk})
	return body + 1
}

// ---- constants, macros -------------------------------------------------------

// A Const is a constant or a static: `types.NAME` in a clause is whatever it
// says that day.
type Const struct {
	Name   string
	Kind   string
	Mut    bool
	Mods   []string
	Owner  string
	Header string
	Line   int
	Type   string
	Text   string
	Public bool
	Test   bool
	Attrs  []string
}

func (p *parser) constant(i, b, start int, attrs []string, pub, test bool, mods []string, sc scope) int {
	toks := p.f.toks
	n := i + 1
	mut := p.is(n, "mut")
	if mut {
		n++
	}
	if !p.is(n+1, ":") {
		return -1 // an `impl const`, or a `const { .. }` block
	}
	c := p.semicolon(n, b)
	equal := c
	for j := n + 2; j < c; j++ {
		if p.is(j, "=") {
			equal = j
			break
		}
		if openers[toks[j].Text] {
			if e := p.f.end[j]; e > j && e < c {
				j = e
			}
		}
	}
	p.f.Consts = append(p.f.Consts, &Const{
		Name: toks[n].Text, Kind: toks[i].Text, Mut: mut, Mods: mods, Owner: sc.owner, Header: sc.header,
		Line: toks[n].Line, Type: p.text(n+2, equal), Text: p.text(i, c), Public: pub, Test: test, Attrs: attrs,
	})
	return c + 1
}

// A Macro is a `macro_rules!` whose rules write contracts. Its calls are not
// read here, so each contract it writes is read by hand.
type Macro struct {
	Name  string
	Line  int
	Calls int
}

func (p *parser) macro(i, b int) int {
	toks := p.f.toks
	if !p.is(i+1, "!") || i+2 >= b {
		return -1
	}
	for j := i + 3; j < b; j++ {
		if toks[j].Kind != Punct || !openers[toks[j].Text] {
			continue
		}
		body := p.f.end[j]
		if body <= j {
			return -1
		}
		for k := j; k <= body; k++ {
			if toks[k].Kind == Clause {
				p.f.Macros = append(p.f.Macros, &Macro{Name: toks[i+2].Text, Line: toks[i].Line})
				break
			}
		}
		return body + 1
	}
	return -1
}
