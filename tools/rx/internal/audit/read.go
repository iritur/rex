// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"slices"
	"strings"
	"unicode"

	"example.invalid/rex/tools/rx/internal/rattle"
)

// An Item is one thing a person has to read to trust a crate's verdict.
type Item struct {
	Kind string // contract, definition, constant, type, model, trait, by-hand, invariant, theorem
	Name string
	File string // where it stands in the repository
	Line int
	Text string // what it says, clauses and all
	By   string // the item that cites it; a contract is cited by none
}

// ---- whose contracts a person has to read ------------------------------------

// findSurface decides whose contracts a person has to read.
//
// A program's verdict is about `main`: the other contracts in it are checked
// against their callers and add nothing to it. A library promises what its
// public items say, so its surface is every public function — one that is
// `pub` in an open module, or that a `pub use` gives — and every method of a
// type the surface names, since a public function can hand out a type that
// stands in a private module.
func (c *Crate) findSurface() {
	var live []*rattle.Fn
	for _, f := range c.Files {
		for _, fn := range f.Fns {
			if !fn.Test && (fn.Body || fn.Foreign == "") { // a foreign declaration is not ours; lint-frame refuses it
				live = append(live, fn)
			}
		}
	}
	if c.Program() {
		for _, fn := range live {
			if fn.Name == "main" && len(fn.Mods) == 0 && fn.Owner == "" {
				c.Surface = append(c.Surface, fn)
			}
		}
	} else {
		named := map[string]bool{}
		for seen := -1; seen != len(named); {
			seen = len(named)
			c.Surface = nil
			handOut := map[string]bool{}
			for _, fn := range live {
				switch {
				case fn.Owner != "":
					if (fn.Public || fn.InTrait || fn.Trait != "") && c.publicType(fn.Owner, named) {
						c.Surface = append(c.Surface, fn)
					}
				case fn.Public && c.open(fn) || slices.Contains(c.Exports, fn.Name) || len(fn.Mods) > 0 && slices.Contains(c.Globs, fn.Mods[0]):
					c.Surface = append(c.Surface, fn)
				}
			}
			for _, fn := range c.Surface {
				for _, w := range fn.Words {
					if c.hasType(w) {
						handOut[w] = true
					}
				}
			}
			named = handOut
		}
	}
	for _, fn := range live {
		if c.contracted(fn) && !slices.Contains(c.Surface, fn) {
			c.Internal++
		}
	}
	for _, fn := range c.Surface {
		if c.contracted(fn) || !(returns(fn) || mutates(fn)) {
			continue
		}
		// A program's verdict is about `main`, and a `main` that promises
		// nothing is read by the rule `main`, not queued.
		if c.Program() {
			continue
		}
		// Where a trait of ours declares a method, the contract it owes is
		// the trait's to write, and each impl's method is not owed another.
		if d, _ := c.declared(fn); d != nil {
			continue
		}
		if !c.inRattle(fn) {
			c.Dialect++
			continue
		}
		why := "returns a value"
		if !returns(fn) {
			why = "changes what a reference points to"
		}
		c.Owed = append(c.Owed, &Debt{Path: fn.Path, File: c.file(fn), Line: fn.Line, Why: why + " and promises nothing"})
	}
}

// inRattle says whether a function was read from a `.rt` file, where alone
// Rattle takes a contract. A `.rs` file is the dialect (RFC 0005).
func (c *Crate) inRattle(fn *rattle.Fn) bool {
	return strings.HasSuffix(c.file(fn), ".rt")
}

// open says whether every module a function stands in is `pub`.
func (c *Crate) open(fn *rattle.Fn) bool {
	for i := range fn.Mods {
		if !c.Mods[strings.Join(fn.Mods[:i+1], "::")] {
			return false
		}
	}
	return true
}

func (c *Crate) hasType(name string) bool {
	for _, t := range c.Types {
		if t.Name == name && !t.Test {
			return true
		}
	}
	return false
}

// publicType says whether a type is one a caller can name.
func (c *Crate) publicType(name string, named map[string]bool) bool {
	for _, t := range c.Types {
		if t.Name != name || t.Test {
			continue
		}
		if named[name] || slices.Contains(c.Exports, name) {
			return true
		}
		if !t.Public {
			return false
		}
		for i := range t.Mods {
			if !c.Mods[strings.Join(t.Mods[:i+1], "::")] {
				return false
			}
		}
		return true
	}
	return false
}

// returns says whether a function gives back a value a contract could speak of.
func returns(fn *rattle.Fn) bool {
	return fn.Result != "" && fn.Result != "()" && fn.Result != "!"
}

// mutates says whether a function can change what a reference points to.
func mutates(fn *rattle.Fn) bool {
	for _, p := range fn.Params {
		if p.MutRef {
			return true
		}
	}
	return false
}

// ---- what they rest on -------------------------------------------------------

// follow lists what the surface's contracts rest on, in the order a person
// reads them: the definitions, constants, models, types and invariants they
// cite, and what they cite in Rattle's own library. A function with no
// clause cites nothing.
func (c *Crate) follow(r *Report) {
	k := &reader{c: c, r: r, seen: map[string]bool{}}
	var read []*rattle.Fn
	for _, fn := range c.Surface {
		if c.contracted(fn) && c.inRattle(fn) {
			read = append(read, fn)
			k.add(Item{Kind: "contract", Name: fn.Path, File: c.file(fn), Line: fn.Line, Text: contractText(c, fn)})
		}
	}
	// A method reads `self` through its type's model, and a signature's type
	// carries its invariant.
	for _, fn := range read {
		for _, w := range fn.Words {
			k.named(w, fn.Path)
		}
		if fn.Owner != "" {
			k.named(fn.Owner, fn.Path)
		}
		// A trait another crate declares is read where it is declared.
		if d, home := c.declared(fn); d != nil && home != c {
			for _, t := range home.Types {
				if t.Name == fn.Trait && !t.Test {
					home.typeOrTrait(k, t, fn.Path)
				}
			}
		}
	}
	for _, fn := range read {
		im := k.imports(fn)
		for _, cl := range c.clausesOf(fn) {
			if cl.Text != "" {
				k.rest = append(k.rest, citation{text: cl.Text, im: im, by: fn.Path})
			}
		}
	}
	k.drain()
	for _, fn := range read {
		for _, p := range c.proofsOf(fn) {
			k.add(Item{Kind: p.kind(), Name: p.decl.Name, File: p.file.File.Path, Line: p.decl.Line, Text: p.decl.Text, By: fn.Path})
			k.rest = append(k.rest, citation{text: p.decl.Text, im: p.file.File.Imports, by: p.decl.Name, antt: true})
		}
	}
	k.drain()
	for _, p := range c.looseProofs() {
		k.add(Item{Kind: p.kind(), Name: p.decl.Name, File: p.file.File.Path, Line: p.decl.Line, Text: p.decl.Text})
	}
	// A proof by hand replaces the compiler's own, whoever calls the function:
	// one that proves an internal function is read here, and only here.
	for _, f := range c.Files {
		for _, fn := range f.Fns {
			if fn.Test || !c.inRattle(fn) || slices.Contains(c.Surface, fn) {
				continue
			}
			for _, p := range c.proofsOf(fn) {
				if p.kind() == "by-hand" {
					k.add(Item{Kind: p.kind(), Name: p.decl.Name, File: p.file.File.Path, Line: p.decl.Line, Text: p.decl.Text, By: fn.Path + " (internal)"})
					k.rest = append(k.rest, citation{text: p.decl.Text, im: p.file.File.Imports, by: p.decl.Name, antt: true})
				}
			}
		}
	}
	k.drain()
}

// contracted says whether a function is read by a contract: the clauses it
// writes, or for a method of an impl what its trait declares, which the
// method inherits.
func (c *Crate) contracted(fn *rattle.Fn) bool {
	if fn.Contracted() {
		return true
	}
	d, _ := c.declared(fn)
	return d != nil && d.Contracted()
}

// declared is the method's declaration in its trait, whose contract an impl's
// method is held to and a caller reads, and the crate the trait stands in: a
// trait another crate of ours declares is read there. Two traits of one name
// declare none of them.
func (c *Crate) declared(fn *rattle.Fn) (*rattle.Fn, *Crate) {
	if fn.Trait == "" || fn.InTrait || c.r == nil {
		return nil, nil
	}
	var found *rattle.Fn
	var home *Crate
	for _, cr := range c.r.Crates {
		for _, f := range cr.Files {
			for _, d := range f.Fns {
				if d.InTrait && d.Trait == fn.Trait && d.Name == fn.Name {
					if found != nil && found != d {
						return nil, nil
					}
					found, home = d, cr
				}
			}
		}
	}
	return found, home
}

// clausesOf is the whole contract a function is read by: its own clauses, and
// for a method of an impl the clauses its trait declares, which the method
// inherits and cannot weaken.
func (c *Crate) clausesOf(fn *rattle.Fn) []rattle.Tok {
	d, _ := c.declared(fn)
	if d != nil {
		return append(append([]rattle.Tok{}, d.Clauses...), fn.Clauses...)
	}
	return fn.Clauses
}

// ownTrait says whether the contract a method is held to is this crate's to
// write: the trait is declared here, or the method is no trait's.
func (c *Crate) ownContract(fn *rattle.Fn) bool {
	return fn.Trait == "" || fn.InTrait || c.hasType(fn.Trait)
}

// A proof is one declaration of the crate's `proofs/` that a function's proof
// rests on.
type proof struct {
	file *Spec
	decl *rattle.Decl
}

// kind is what the declaration is: the script that replaces the compiler's
// own proof, an invariant, or a theorem the script cites.
func (p proof) kind() string {
	switch {
	case strings.HasSuffix(p.decl.Name, "-by_hand"):
		return "by-hand"
	case p.file.Rel == invariants:
		return "invariant"
	}
	return "theorem"
}

// invariants is the one proof file no folder declares by a `pub mod` line;
// its module is the crate's `crate.invariants` (Rattle, reference: the layout).
const invariants = "proofs/Invariants.antt"

// proofsOf returns the declarations of `proofs/` named after fn — `FN` as the
// prover writes it, then a dash and a word. They are its loop invariants and
// its measures, the ghost values its callers give it, the contract of a block
// in it, the theorems its by-hand proof cites and that proof itself,
// `FN-by_hand`, which replaces the compiler's.
func (c *Crate) proofsOf(fn *rattle.Fn) []proof {
	var out []proof
	for _, s := range c.proofFiles() {
		for _, d := range s.File.Decls {
			if d.Name == fn.Prover || strings.HasPrefix(d.Name, fn.Prover+"-") {
				out = append(out, proof{s, d})
			}
		}
	}
	return out
}

// looseProofs returns the declarations of `proofs/` named after no function
// of the crate: the size of a type whose drop is derived, or a description of
// a static, which the compiler holds to the item's type but whose value is
// the author's to choose. A program's verdict is about `main` and rests on
// none.
func (c *Crate) looseProofs() []proof {
	if c.Program() {
		return nil
	}
	var out []proof
	for _, s := range c.proofFiles() {
		for _, d := range s.File.Decls {
			if !c.namedAfter(d.Name) {
				out = append(out, proof{s, d})
			}
		}
	}
	return out
}

// namedAfter says whether a declaration's name begins with a function's, as
// the prover writes it.
func (c *Crate) namedAfter(name string) bool {
	for _, f := range c.Files {
		for _, fn := range f.Fns {
			if !fn.Test && (name == fn.Prover || strings.HasPrefix(name, fn.Prover+"-")) {
				return true
			}
		}
	}
	return false
}

// proofFiles are the crate's `proofs/`, the invariants first and the rest by
// their path.
func (c *Crate) proofFiles() []*Spec {
	var first, rest []*Spec
	for _, s := range c.Specs {
		if !strings.HasPrefix(s.Rel, "proofs/") {
			continue
		}
		if s.Rel == invariants {
			first = append(first, s)
		} else {
			rest = append(rest, s)
		}
	}
	return append(first, rest...)
}

// file is where an item of a source file was read.
func (c *Crate) file(item any) string {
	return c.At[item]
}

// A reader follows citations one at a time, each in the scope it was made in.
type reader struct {
	c    *Crate
	r    *Report
	seen map[string]bool
	rest []citation
}

// A citation is text to read for names, with the imports of the scope it
// stands in.
type citation struct {
	text string
	im   []rattle.Import
	by   string
	antt bool // the text is an `.antt` file's, where `specs.` and `types.` name nothing
}

func (k *reader) add(it Item) {
	key := it.File + ":" + it.Name
	if k.seen[key] {
		return
	}
	k.seen[key] = true
	k.c.Items = append(k.c.Items, &it)
}

func (k *reader) drain() {
	for len(k.rest) > 0 {
		next := k.rest[0]
		k.rest = k.rest[1:]
		k.cite(next)
	}
}

// imports are the names a function's clauses may use: what the `ghost { .. }`
// blocks around it bring.
func (k *reader) imports(fn *rattle.Fn) []rattle.Import {
	var out []rattle.Import
	for _, g := range fn.Imports {
		out = append(out, rattle.ReadImports(g.Text)...)
	}
	return out
}

// cite reads text for the names it uses.
func (k *reader) cite(c citation) {
	for _, w := range rattle.Words(rattle.Blank([]byte(c.text))) {
		if isName(w) {
			k.resolve(w, c)
		}
	}
}

func isName(w string) bool {
	for _, r := range w {
		return unicode.IsLetter(r) || r == '_'
	}
	return false
}

// resolve follows one name to what defines it. A name a clause imports means
// what its module says; in a source file `specs.x` and `types.x` are the
// crate's own; and a name that is none of these is a parameter, a local or
// the prelude's, which nothing here has to find.
func (k *reader) resolve(w string, c citation) {
	head, rest, _ := strings.Cut(w, ".")
	for _, im := range c.im {
		if target, ok := im.Names[head]; ok {
			p := im.Path
			if target != "" {
				p += "." + target
			}
			if rest != "" {
				p += "." + rest
			}
			k.follow(p, c.by)
			return
		}
	}
	if c.antt {
		return
	}
	switch head {
	case "specs":
		if rest != "" {
			k.follow("Rattle."+k.c.Name+".specs."+rest, c.by)
		}
	case "types":
		if rest != "" {
			k.c.typeOf(k, rest, c.by)
		}
	}
}

// follow reads a module path. What is Rattle's own or its logic's is named
// and left: the pin covers it. What is ours is read where it is declared, and
// a crate of ours that is not in the tree is said so.
func (k *reader) follow(p, by string) {
	owner, rest, more := strings.Cut(strings.TrimPrefix(p, "Rattle."), ".")
	if !isOurs(owner) {
		if _, seen := k.c.External[p]; !seen {
			k.c.External[p] = by
		}
		return
	}
	cr := k.r.byName[owner]
	if cr == nil {
		k.r.block(p, "%s cites %s, and no crate in the tree is named %s", by, p, owner)
		return
	}
	if !more {
		k.add(Item{Kind: "definition", Name: p, File: cr.Dir, Text: "the crate " + cr.Name + " as a module", By: by})
		return
	}
	if rest == "types" {
		return // the module whole: there is nothing in it to read
	}
	if strings.HasPrefix(rest, "types.") {
		cr.typeOf(k, strings.TrimPrefix(rest, "types."), by)
		return
	}
	cr.antt(k, rest, by)
}

// isOurs says whether a module path begins with a crate of ours: every crate
// of ours is `rx_…`, and none of Rattle's is (tools/bazel/crates.bzl).
func isOurs(owner string) bool { return strings.HasPrefix(owner, "rx_") }

// compilerWritten says whether the rest of a crate's path names what Rattle
// writes for the crate at each proof — its goals, what the invariants give
// them and the contracts it derives — and not what the crate says itself.
// `crate.proofs` and `crate.invariants` are the crate's own files.
func compilerWritten(segs []string) bool {
	return segs[0] == "contracts" || segs[0] == "crate" && (len(segs) < 2 || segs[1] != "proofs" && segs[1] != "invariants")
}

// antt follows a path into a crate's `.antt` files: the longest prefix that
// is a module is the module, and what is left names a declaration in it, or a
// name one of its imports brings.
func (c *Crate) antt(k *reader, rest, by string) {
	segs := strings.Split(rest, ".")
	if compilerWritten(segs) {
		// `crate.needs`, `crate.given`, `crate.contracts`, `contracts.X`: the compiler writes these.
		if _, seen := c.External["Rattle."+c.Name+"."+rest]; !seen {
			c.External["Rattle."+c.Name+"."+rest] = by
		}
		return
	}
	for n := len(segs); n > 0; n-- {
		s := c.module(segs[:n])
		if s == nil {
			continue
		}
		if left := segs[n:]; len(left) > 0 {
			c.declaration(k, s, left, by)
		} else {
			k.add(Item{Kind: "definition", Name: rest, File: s.File.Path, By: by, Text: "the module " + s.Module})
		}
		return
	}
	if c.lost() {
		return
	}
	k.r.block("Rattle."+c.Name+"."+rest, "%s cites Rattle.%s.%s, and the crate has no module of that name", by, c.Name, rest)
}

// module is the spec file whose module is the one the segments name.
func (c *Crate) module(segs []string) *Spec {
	name := "Rattle." + c.Name + "." + strings.Join(segs, ".")
	for _, s := range c.Specs {
		if s.Module == name {
			return s
		}
	}
	return nil
}

// declaration reads what a name is in a module: a declaration of its own, or
// one an import, or a glob, of the module brings.
func (c *Crate) declaration(k *reader, s *Spec, left []string, by string) {
	name, more := left[0], left[1:]
	if len(more) == 0 {
		for _, d := range s.File.Decls {
			if d.Name == name {
				k.add(Item{Kind: "definition", Name: d.Name, File: s.File.Path, Line: d.Line, Text: d.Text, By: by})
				k.rest = append(k.rest, citation{text: d.Text, im: s.File.Imports, by: d.Name, antt: true})
				return
			}
		}
	}
	for _, im := range s.File.Imports {
		if target, ok := im.Names[name]; ok {
			p := im.Path
			if target != "" {
				p += "." + target
			}
			if len(more) > 0 {
				p += "." + strings.Join(more, ".")
			}
			k.follow(p, by)
			return
		}
		if _, glob := im.Names["*"]; glob && !im.Module {
			k.follow(im.Path+"."+strings.Join(left, "."), by)
			return
		}
	}
	if c.lost() {
		return
	}
	k.r.block(s.Module+"."+strings.Join(left, "."), "%s cites %s.%s, and %s declares no such name", by, s.Module, strings.Join(left, "."), s.File.Path)
}

// typeOf reads a name in a crate's `types` module, which the compiler makes
// from its source: every constant and static by its path, every struct, enum
// and variant by its path, and names of each type's own — `T-head`, `T-id`,
// `T-name` and `T-stage`. A contract that cites `types.LIMIT` rests on
// whatever the code defines that day, and one that cites a type's head rests
// on the struct; so each is listed where it is declared, and a name the
// source has nothing for is said so.
func (c *Crate) typeOf(k *reader, rest, by string) {
	for _, v := range c.Consts {
		if !v.Test && typesName(v.Mods, v.Header, v.Name) == rest {
			k.add(Item{Kind: "constant", Name: v.Name, File: c.file(v), Line: v.Line, Text: v.Text, By: by})
			return
		}
	}
	path, member, _ := strings.Cut(rest, ".")
	if t := c.typeAt(path); t != nil && (member == "" || slices.Contains(t.Variants, member)) {
		c.typeOrTrait(k, t, by)
		return
	}
	for _, t := range c.Types {
		if !t.Test && slices.Contains(t.Variants, path) { // a variant of the crate's root, as `types.E`
			c.typeOrTrait(k, t, by)
			return
		}
	}
	// A name the compiler makes of a type: the path without its last segment.
	if last := strings.LastIndex(path, "-"); last > 0 {
		if t := c.typeAt(path[:last]); t != nil {
			c.typeItem(k, t, by, "as types."+rest)
			return
		}
	}
	if c.lost() {
		return
	}
	k.r.block(c.Name+".types."+rest, "%s cites types.%s, and %s declares no constant, type or variant of that name", by, rest, c.Name)
}

// typeAt is the type a `types` path names: the modules it stands in, joined
// to its name by dashes.
func (c *Crate) typeAt(path string) *rattle.Type {
	for _, t := range c.Types {
		if !t.Test && typesName(t.Mods, "", t.Name) == path {
			return t
		}
	}
	return nil
}

// typesName is how a clause writes an item of the source: the modules it
// stands in, and its impl, joined to its name by dashes.
func typesName(mods []string, header, name string) string {
	return strings.Join(slices.DeleteFunc(append(append([]string{}, mods...), header, name), func(s string) bool { return s == "" }), "-")
}

// named lists what a name in a signature makes a contract rest on: a type's
// invariant and its model, and a trait's members with the contracts of the
// methods it declares.
func (k *reader) named(w, by string) {
	c := k.c
	for _, t := range c.Types {
		if t.Name == w && !t.Test {
			c.typeOrTrait(k, t, by)
		}
	}
	c.models(k, w, by)
}

// typeOrTrait lists a type whose invariant a contract rests on, or a trait
// that says anything: a trait whose methods promise nothing and carry no mark
// is a name, and there is nothing in it to read.
func (c *Crate) typeOrTrait(k *reader, t *rattle.Type, by string) {
	if t.Kind == "trait" {
		if text := traitText(c, t); text != t.Signature {
			k.add(Item{Kind: "trait", Name: t.Name, File: c.file(t), Line: t.Line, Text: text, By: by})
		}
		return
	}
	if len(t.Ghosts) == 0 {
		return
	}
	c.typeItem(k, t, by, "")
}

// typeItem lists a type as what a citation rests on: its declaration, with
// the ghost members that are its invariant, and the name it was cited by when
// that is not its own.
func (c *Crate) typeItem(k *reader, t *rattle.Type, by, as string) {
	text := t.Signature
	for _, g := range t.Ghosts {
		text += "\n" + clauseLine(g)
	}
	if as != "" {
		text += "\n    -- " + as
	}
	k.add(Item{Kind: "type", Name: t.Name, File: c.file(t), Line: t.Line, Text: text, By: by})
}

// models lists the ghost members an impl gives a type: what a clause sees of
// its values.
func (c *Crate) models(k *reader, owner, by string) {
	var found []*rattle.Ghost
	for _, g := range c.Ghosts {
		if !g.InTrait && g.Owner == owner {
			found = append(found, g)
		}
	}
	for _, g := range found {
		if g.Trait == "" || slices.ContainsFunc(found, func(o *rattle.Ghost) bool { return o != g && o.Trait == g.Trait && o.Line < g.Line }) {
			continue
		}
		text := "impl " + g.Trait + " for " + owner
		for _, m := range found {
			if m.Trait == g.Trait {
				text += "\n" + clauseLine(m.Tok)
			}
		}
		k.add(Item{Kind: "model", Name: "impl " + g.Trait + " for " + owner, File: c.file(g), Line: g.Line, Text: text, By: by})
	}
}

// traitText is a trait as a caller reads it: its header, its ghost members and
// every method it declares, with the method's marks and its contract. A mark
// on a method is part of what a generic function's own mark rests on.
func traitText(c *Crate, t *rattle.Type) string {
	text := t.Signature
	for _, g := range c.Ghosts {
		if g.InTrait && g.Owner == t.Name {
			text += "\n" + clauseLine(g.Tok)
		}
	}
	for _, f := range c.Files {
		for _, fn := range f.Fns {
			if fn.InTrait && fn.Owner == t.Name && (fn.Contracted() || len(fn.Attrs) > 0) {
				text += "\n    " + strings.ReplaceAll(contractText(c, fn), "\n", "\n    ")
			}
		}
	}
	return text
}

// ---- how a clause is written -------------------------------------------------

// clauseLine is a clause on one line, as it is written and under its
// signature. A ghost member is written with its type and its value.
func clauseLine(t rattle.Tok) string {
	if t.Word != "ghost" {
		s := "    " + t.Word
		if t.Star {
			s += "*"
		}
		if t.Name != "" {
			s += " " + t.Name
		}
		return s + " { " + rattle.Squeeze([]byte(t.Text)) + " }"
	}
	s := "    ghost " + t.Name
	if t.Type != "" {
		s += " : { " + rattle.Squeeze([]byte(t.Type)) + " }"
	}
	if t.Text != "" && t.Text != t.Type {
		s += " = { " + rattle.Squeeze([]byte(t.Text)) + " }"
	}
	return s + ";"
}

// contractText is a function's signature, its marks and the whole of its
// contract. A method of an impl is read by what its trait declares too, and
// those clauses are written with the trait's name beside them.
func contractText(c *Crate, fn *rattle.Fn) string {
	text := fn.Signature
	for i := len(fn.Attrs) - 1; i >= 0; i-- {
		text = "#[" + fn.Attrs[i] + "] " + text
	}
	for _, cl := range fn.Clauses {
		text += "\n" + clauseLine(cl)
	}
	if d, _ := c.declared(fn); d != nil {
		for _, cl := range d.Clauses {
			text += "\n" + clauseLine(cl) + "  <- " + d.Trait
		}
	}
	return text
}
