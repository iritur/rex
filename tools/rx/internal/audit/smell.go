// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"

	"example.invalid/rex/tools/rx/internal/rattle"
)

// The severity of a finding.
const (
	// Warning is held by the lint: the gate is red on one, unless an
	// allowance in tools/policy/contracts.toml covers it and says why.
	Warning = "warning"
	// Note is for the report alone: true, and for a reader to weigh.
	Note = "note"
)

// Where a rule's shape is listed as one Rattle's compiler takes with no word.
const (
	threat    = "Rattle's threat model, Contracts that mislead"
	claims    = "Rattle's threat model, Some claims cover less than they seem to"
	unclaimed = "Rattle's threat model, What isn't claimed"
)

// A Rule is one shape a contract is read for.
type Rule struct {
	Name     string
	Severity string
	Holds    string // what a contract of that shape has to say
	From     string // where Rattle lists the shape, or "" when the shape is our own
}

// Rules are the shapes a contract is read for, in the order they are read.
// Each warning is a way a contract says less than it seems to; Rattle's
// compiler takes each with no word, and where its own threat model lists the
// shape, From says so and the rule says what that page says. Its front end
// is trusted, and it reads a contract as text: two of the rules, `new` and
// `starred`, are checks it makes of the text and says it misses forms of, and
// are made here on the clause as it is lexed.
//
// They are read on the public surface alone. An internal contract that says
// little makes its caller's proof harder and weakens nothing: the caller is
// proved from it and still owes its own contract. A note is true of a
// contract and for a reader to weigh, and no rule holds.
var Rules = []Rule{
	{Name: "result", Severity: Warning, Holds: "A function that returns a value has an `ensures` that says what the value is"},
	{Name: "mut", Severity: Warning, Holds: "A function that takes a `&mut` has an `ensures` that says what it becomes"},
	{Name: "old", Severity: Note, Holds: "An `ensures` that says what a `&mut` becomes and never what it was: read whether anything of the earlier contents was meant to survive"},
	{Name: "new", Severity: Warning, From: threat, Holds: "No clause that speaks of the call names a `&mut`'s last value: a precondition, a `total_if` or a `panics_only_if` cannot know it, and the contract can say nothing"},
	{Name: "starred", Severity: Warning, From: threat, Holds: "No starred clause names a `&mut`'s `.new`: it is not known there"},
	{Name: "trivial", Severity: Warning, Holds: "No clause holds of everything, and no precondition of nothing"},
	{Name: "pattern", Severity: Warning, From: threat, Holds: "A pattern compares with a constant or a literal; it binds no variable of that name"},
	{Name: "shadow", Severity: Warning, From: threat, Holds: "No binder in a clause takes a parameter's name, since the name is then not the parameter"},
	{Name: "opaque", Severity: Warning, From: threat, Holds: "No clause equates the result with a cell, an atomic or a `Weak`: a clause sees nothing inside one"},
	{Name: "renamed", Severity: Note, From: threat, Holds: "A trait's clauses use the trait's names for the parameters, even if an impl swaps them"},
	{Name: "override", Severity: Warning, From: threat, Holds: "A method that overrides a default body marked `#[total]` or `#[never_panics]` carries the mark itself: the trait's does not bind it"},
	{Name: "io", Severity: Warning, From: claims, Holds: "A function that speaks of its IO says with `always io` that it made no other calls"},
	{Name: "main", Severity: Warning, Holds: "A program's `main` states what it promises"},
	{Name: "unconfined", Severity: Warning, From: claims, Holds: "A program's `main` speaks of its IO or is total: else a function in it can do IO or exit, whatever its own contract says"},
	{Name: "macro", Severity: Warning, Holds: "No macro writes a contract, since no reader would see the calls"},
	{Name: "ends", Severity: Note, Holds: "An `ensures` holds only if the function returns, and nothing says that this one does"},
	{Name: "prove", Severity: Note, From: unclaimed, Holds: "A `prove!` is a hint for the generated proof, and no part of any theorem"},
	{Name: "arith", Severity: Note, From: threat, Holds: "A clause is AnTT: `-` stops at 0, a division by 0 gives 0 and `^` is a power"},
	{Name: "const", Severity: Note, From: claims, Holds: "A `const fn`'s `requires` binds no constant that calls it"},
	{Name: "bounds", Severity: Note, From: claims, Holds: "A generic function's `#[total]` or `#[never_panics]` holds only if its bounds' methods have that mark"},
	{Name: "spec", Severity: Note, From: threat, Holds: "A `spec` replaces the crate's `#![total]` and `#![never_panics]` for its function"},
	{Name: "file", Severity: Note, From: claims, Holds: "`always io` says nothing of a `File` the function is given"},
}

// RuleOf is the rule of a name, or nil.
func RuleOf(name string) *Rule {
	for i := range Rules {
		if Rules[i].Name == name {
			return &Rules[i]
		}
	}
	return nil
}

func ruleNames() string {
	var names []string
	for _, r := range Rules {
		names = append(names, r.Name)
	}
	return strings.Join(names, ", ")
}

// A Finding is one contract that says less than it seems to, or one thing
// about a contract that a reader should know.
type Finding struct {
	Rule     string // one of Rules
	Severity string
	Crate    string // the crate's directory
	Function string // the function's path, as a person writes it; a macro's name
	File     string
	Line     int
	Msg      string
}

// found records a finding on a contract. fn is the function, or for a
// finding about a macro holds its name alone.
func (c *Crate) found(rule string, fn *rattle.Fn, file string, line int, format string, args ...any) {
	f := &Finding{Rule: rule, Severity: RuleOf(rule).Severity, Crate: c.Dir, Function: fn.Path, File: file, Line: line, Msg: fmt.Sprintf(format, args...)}
	if f.Severity == Warning {
		c.Findings = append(c.Findings, f)
	} else {
		c.Notes = append(c.Notes, f)
	}
}

// known is what a pattern's word may be mistaken for: a constant of the
// crate, which a clause writes `types.NAME`, or a variant, whose name in a
// pattern's argument binds wherever the value is not the enum itself.
type known struct {
	consts   map[string]bool
	variants map[string]bool
}

// smell reads the surface's contracts for the shapes in Rules.
func (c *Crate) smell() {
	names := known{consts: map[string]bool{}, variants: map[string]bool{}}
	for _, v := range c.Consts {
		names.consts[v.Name] = !v.Test
	}
	for _, t := range c.Types {
		if !t.Test {
			for _, v := range t.Variants {
				names.variants[v] = true
			}
		}
	}
	total := c.crateIsTotal()
	for _, fn := range c.Surface {
		// A function with no clause owes a contract, and is queued as such;
		// the rules read what a contract says. A program's `main` is read
		// either way, since what it promises is the program's verdict.
		if !c.inRattle(fn) || !c.contracted(fn) && !(c.Program() && fn.Name == "main") {
			continue
		}
		c.read(fn, names, total)
	}
	for _, m := range c.Macros {
		// The finding is the macro's, and names it where a function's path stands.
		c.found("macro", &rattle.Fn{Path: m.Name}, c.file(m), m.Line, "macro_rules! %s writes contracts, and its %d call sites are not read here. Write each contract where its call stands, or allow the macro with its reason", m.Name, m.Calls)
	}
}

// crateIsTotal says whether the crate's root marks every function total, as
// `#![total]` does. A function's own `#[partial]` cancels that for itself.
func (c *Crate) crateIsTotal() bool {
	for _, f := range c.Files {
		if f.Path == c.Root || strings.HasSuffix(f.Path, "/"+c.Root) {
			return marked(f.Attrs, "total") || marked(f.Attrs, "total(derives)")
		}
	}
	return false
}

func marked(attrs []string, mark string) bool {
	for _, a := range attrs {
		if a == mark {
			return true
		}
	}
	return false
}

// A contract is a function's clauses by kind.
type contract struct {
	ensures []rattle.Tok // `ensures`, named or not: what holds once it returns
	starred []rattle.Tok // `requires*` and `ensures*`: the raw memory it takes and gives back
	io      []rattle.Tok // `requires io` and `ensures io`
	always  []rattle.Tok // `always io`: what holds after each call it makes
	spec    []rattle.Tok // a `spec`: the whole contract, written out
	ends    []rattle.Tok // `total_if`: under what it returns
	panics  []rattle.Tok // `panics_only_if`: under what it may panic
	pre     []rattle.Tok // `requires`, named or not
}

func clauses(fn *rattle.Fn) contract {
	k := contract{}
	for _, t := range fn.Clauses {
		switch {
		case t.Word == "ensures" && t.Name == "io", t.Word == "requires" && t.Name == "io":
			k.io = append(k.io, t)
		case t.Word == "ensures" && t.Star, t.Word == "requires" && t.Star:
			k.starred = append(k.starred, t)
		case t.Word == "ensures":
			k.ensures = append(k.ensures, t)
		case t.Word == "requires":
			k.pre = append(k.pre, t)
		case t.Word == "always":
			k.always = append(k.always, t)
		case t.Word == "spec":
			k.spec = append(k.spec, t)
		case t.Word == "total_if":
			k.ends = append(k.ends, t)
		case t.Word == "panics_only_if":
			k.panics = append(k.panics, t)
		}
	}
	return k
}

// post is every clause that says what holds once the function has returned:
// `ensures`, `ensures*` and `ensures io`.
func post(k contract) []rattle.Tok {
	var out []rattle.Tok
	for _, group := range [][]rattle.Tok{k.ensures, k.starred, k.io} {
		for _, t := range group {
			if t.Word == "ensures" {
				out = append(out, t)
			}
		}
	}
	return out
}

// starred is every clause that owns what the function takes and gives back
// — `requires*`, `ensures*`, `requires io` and `always io` — where a `&mut`'s
// last value is not known. Of the clauses of IO, only `ensures io` may name
// it; in a plain clause and in `canceled` it is the last value. A `spec` is
// written whole, and its post-condition may name it. `total_if` and
// `panics_only_if` may not name it either, and are read under `new` with a
// precondition, since they speak of the call.
func starred(k contract) []rattle.Tok {
	out := append(append([]rattle.Tok{}, k.starred...), k.always...)
	for _, t := range k.io {
		if t.Word == "requires" {
			out = append(out, t)
		}
	}
	return out
}

// The compiler refuses a parameter's `new` wherever it is not known — in a
// `requires`, `requires io`, `always io`, `total_if`, `panics_only_if`,
// `requires*` and `ensures*` — by a check of the text (Rattle's
// `compiler/proving/descriptions/src/clauses/misread.rt`) or, for a starred
// clause, when it is stated. Rattle's contract reference says of that check
// that it misses a `&pin mut` and the rest of a line after any `--`, even
// one in a string. Both were put to the compiler at the pinned commit on
// 2026-12-20. Through each it accepted a precondition that reads the last
// value, and gave its verdict to a function with an empty body and this
// contract:
//
//	requires { x.new ≡ 5 }
//	ensures { x.new ≡ 5 }
//
// on a `&pin mut`, and on a `&mut` with `((λ (s : String). s ≡ s) "a--b") ×`
// written before `x.new` on the line. No caller can meet such a
// precondition: a caller is refused, shown the value it would have to know.
// So the function is dead with a contract that reads as a promise. A starred
// clause is refused when it is stated, since the parameter has no field
// `new` there. The two rules are made on the clause as it is lexed, where a
// string is kept whole and `pin` is seen, and so see what the compiler's
// check of the text misses.

// read reads one contract for the shapes in Rules. A method of an impl is
// read by the clauses it writes itself: the contract it inherits from its
// trait is read where the trait declares the method, and whether that says
// what the result is or what a `&mut` becomes is the trait's to answer.
func (c *Crate) read(fn *rattle.Fn, names known, crateTotal bool) {
	k := clauses(fn)
	file, line := c.file(fn), fn.Line
	main := c.Program() && fn.Name == "main" && len(fn.Mods) == 0 && fn.Owner == ""
	inherited := fn.Trait != "" && !fn.InTrait
	declared, _ := c.declared(fn)
	var params []string
	for _, p := range fn.Params {
		params = append(params, p.Name)
	}

	if returns(fn) && !inherited && !speaks(post(k), "result") {
		msg := "returns a value, and no `ensures` says what it is"
		if len(k.ensures) == 0 && len(k.starred)+len(k.io) > 0 {
			msg += ": what it promises is in starred clauses, which speak of the memory the function takes and gives back"
		}
		c.found("result", fn, file, line, "%s", msg)
	}

	var muts []*rattle.Param
	for i := range fn.Params {
		if fn.Params[i].MutRef {
			muts = append(muts, &fn.Params[i])
		}
	}
	// A rule says of one clause once: the same last value reached two ways
	// in one precondition is one thing wrong with it.
	said := map[string]bool{}
	say := func(rule, at string, l int, format string, args ...any) {
		if !said[rule+at+fmt.Sprint(l)] {
			said[rule+at+fmt.Sprint(l)] = true
			c.found(rule, fn, at, l, format, args...)
		}
	}
	for _, p := range muts {
		// A starred clause cannot name `x.new`, a function that gives back a
		// reference has not finished with the borrow, of a type a clause sees
		// nothing inside of there is nothing to say, and an `ensures` that
		// hands the reference to a bound's post-condition says by the
		// closure's own.
		if fn.Contracted() && !inherited && !strings.HasPrefix(fn.Result, "&") && opaqueType.MatchString(p.Type) == false && !speaks(post(k), p.Name+".new") && !hands(post(k), p.Name) {
			c.found("mut", fn, file, line, "can change what `%s` points to, and no `ensures` says what it becomes", p.Name)
		}
		if speaks(k.ensures, p.Name+".new") && !speaks(k.ensures, p.Name+".old") && !givesWhole(k.ensures, p.Name) {
			c.found("old", fn, file, line, "says what `%s` becomes and never what it was, so it may not say what happened to the earlier contents", p.Name)
		}
		for _, t := range k.pre {
			squeezed := rattle.Squeeze(rattle.Blank([]byte(t.Text)))
			switch {
			case speaks([]rattle.Tok{t}, p.Name+".new"):
				say("new", file, t.Line, "has a precondition that speaks of `%s.new`, which can make the whole contract say nothing", p.Name)
			case throughBrackets.MatchString(squeezed):
				say("new", file, t.Line, "has a precondition that reads a reference's last value through brackets, as `( x ).new`, which can make the whole contract say nothing")
			case wholeReference(t.Text, p.Name) && !handed(t.Text, p.Name):
				say("new", file, t.Line, "has a precondition that compares the whole reference `%s`, whose last value it cannot know", p.Name)
			}
		}
		for _, t := range starred(k) {
			if speaks([]rattle.Tok{t}, p.Name+".new") {
				say("starred", file, t.Line, "names `%s.new` in a starred clause, which cannot know a `&mut`'s last value", p.Name)
			}
		}
		for _, group := range [][]rattle.Tok{k.ends, k.panics} {
			for _, t := range group {
				if speaks([]rattle.Tok{t}, p.Name+".new") {
					say("new", file, t.Line, "names `%s.new` in a `%s` clause, which speaks of the call and cannot know a `&mut`'s last value", p.Name, t.Word)
				}
			}
		}
	}
	// `( x ).new` reaches the same value. `speaks` reads no path through
	// brackets; the compiler's check of the text does, and refuses it.
	if len(muts) > 0 {
		for _, t := range k.pre {
			if throughBrackets.MatchString(rattle.Squeeze(rattle.Blank([]byte(t.Text)))) {
				say("new", file, t.Line, "has a precondition that reads a reference's last value through brackets, as `( x ).new`, which can make the whole contract say nothing")
			}
		}
		for _, t := range starred(k) {
			if throughBrackets.MatchString(rattle.Squeeze(rattle.Blank([]byte(t.Text)))) {
				say("starred", file, t.Line, "reads a reference's last value through brackets, as `( x ).new`, in a starred clause, which cannot know it")
			}
		}
	}

	for _, t := range k.ensures {
		c.readEquality(fn, t)
	}

	for _, t := range append(append(append([]rattle.Tok{}, k.ensures...), k.starred...), k.pre...) {
		ws := rattle.Words(rattle.Blank([]byte(t.Text)))
		switch {
		case t.Word == "ensures" && (rattle.Squeeze(rattle.Blank([]byte(t.Text))) == "⊤" || sameBothSides(ws)):
			c.found("trivial", fn, file, t.Line, "`%s` holds of everything", clauseLine(t))
		case t.Word == "requires" && rattle.Squeeze(rattle.Blank([]byte(t.Text))) == "⊥":
			c.found("trivial", fn, file, t.Line, "`%s` holds of nothing: no caller can meet it, and any body satisfies the contract", clauseLine(t))
		}
	}

	for _, t := range fn.Clauses {
		if t.Word == "ghost" && t.Text == "" || t.Word == "prove" || t.Word == "always" || t.Word == "spec" || t.Word == "total_if" || t.Word == "panics_only_if" || t.Word == "canceled" {
			continue
		}
		c.readPatterns(fn, names, params, t.Text, t.Line)
		c.readBinders(fn, params, t)
	}

	// What the method inherits is the trait's: read whether it fits the method.
	if inherited && declared != nil {
		c.readDeclaration(fn, declared)
	}

	if len(k.io) > 0 && len(k.always) == 0 && len(k.spec) == 0 && !main {
		c.found("io", fn, file, line, "speaks of its IO and has no `always io`, so it allows any other calls it likes")
	}
	if main && len(fn.Of("ensures")) == 0 && len(k.always) == 0 {
		c.found("main", fn, file, line, "`main` promises nothing: the program's verdict says memory safety and the crate's marks, and no more")
	}
	if main && len(k.io) == 0 && len(k.always) == 0 && !marked(fn.Attrs, "total") && !crateTotal {
		c.found("unconfined", fn, file, line, "says nothing of its IO and is not total: a function in it whose own contract shows no IO can do some, or exit")
	}
	if len(k.ensures) > 0 && len(k.ends) == 0 && len(k.spec) == 0 && !marked(fn.Attrs, "total") && (marked(fn.Attrs, "partial") || !crateTotal) {
		c.found("ends", fn, file, line, "has an `ensures` and nothing that says it returns: no `#[total]`, no `total_if` and no `spec`")
	}
	c.readNotes(fn, k, crateTotal)
}

// ---- what a clause says of a reference ---------------------------------------

// throughBrackets is a reference's last value reached as `( x ).new` or
// `[x].new`, where no `x.new` stands in the text.
var throughBrackets = regexp.MustCompile(`[)\]]\s*\.\s*new\b`)

// wholeReference says whether clause text names a reference and nothing it
// says of the reference's value: the name alone, or a path into it that is
// not `.old` or `.now`. A precondition that compares the whole reference
// speaks of its last value, which it cannot know: a precondition reads a
// reference as both its values, as the compiler prints a caller's goal.
func wholeReference(text, name string) bool {
	for _, w := range rattle.Words(rattle.Blank([]byte(text))) {
		if w != name && !strings.HasPrefix(w, name+".") {
			continue
		}
		if w == name || !strings.HasPrefix(w, name+".old") && !strings.HasPrefix(w, name+".now") {
			return true
		}
	}
	return false
}

// handed says whether clause text hands a reference to a bound's own
// precondition or post-condition, as `F-Fn.pre change.now flag` and
// `F-Fn.post change.now flag tt`. That is how a generic function honours a
// closure's `requires` and promises by its `ensures`, and what those say of
// the reference is the closure's to answer, where the closure is written.
func handed(text, name string) bool {
	words := rattle.Words(rattle.Blank([]byte(text)))
	bound := false
	for _, w := range words {
		if strings.HasSuffix(w, ".pre") || strings.HasSuffix(w, ".post") {
			bound = true
		} else if bound && w == name {
			return true
		}
	}
	return false
}

// hands says whether one of the clauses hands the reference to a bound's
// post-condition.
func hands(clauses []rattle.Tok, name string) bool {
	for _, t := range clauses {
		if handed(t.Text, name) {
			return true
		}
	}
	return false
}

// speaksText is speaks, for one text.
func speaksText(text, word string) bool {
	for _, w := range rattle.Words(rattle.Blank([]byte(text))) {
		if w == word || strings.HasPrefix(w, word+".") || strings.HasPrefix(w, word+"-") {
			return true
		}
	}
	return false
}

// ---- equality with what a clause cannot see -----------------------------------

// opaqueType is a type a clause sees nothing inside of (Rattle's threat model,
// "Equality can say less than it does in code"): a cell, a lock, an atomic, a
// `Weak`, a file, and a trait object.
var opaqueType = regexp.MustCompile(`\b(Cell|RefCell|OnceCell|Mutex|RwLock|OnceLock|LazyCell|LazyLock|TakeOnce|Weak|File|Atomic[A-Z][A-Za-z0-9]*)\b|\bdyn\b`)

// readEquality reads an `ensures` that equates the result with a parameter
// whose type a clause sees nothing inside of: it then holds of any body.
func (c *Crate) readEquality(fn *rattle.Fn, t rattle.Tok) {
	s := rattle.Squeeze(rattle.Blank([]byte(t.Text)))
	for _, p := range fn.Params {
		kind := opaqueType.FindString(p.Type)
		if kind == "" {
			continue
		}
		if s == "result ≡ "+p.Name || s == p.Name+" ≡ result" {
			c.found("opaque", fn, c.file(fn), t.Line, "`%s` holds of any body: a clause sees nothing inside a `%s`", s, kind)
		}
	}
}

// ---- what a trait declares ------------------------------------------------------

// readDeclaration reads what the trait's declaration of a method says of the
// method that implements it.
func (c *Crate) readDeclaration(fn, d *rattle.Fn) {
	for i := range min(len(fn.Params), len(d.Params)) {
		if fn.Params[i].Name != d.Params[i].Name {
			c.found("renamed", fn, c.file(fn), fn.Line, "names its parameter `%s` where `%s` declares `%s`: the contract it inherits speaks of the trait's names", fn.Params[i].Name, d.Trait, d.Params[i].Name)
			break
		}
	}
	// A mark is a promise only when it says the method ends or never panics;
	// `#[partial]` and the like give something up, and an override that
	// carries none of them promises at least what the default did.
	if d.Body && fn.Body && len(promises(d.Attrs)) > 0 && len(promises(fn.Attrs)) == 0 {
		c.found("override", fn, c.file(fn), fn.Line, "overrides the default body of `%s::%s`, which is marked %s, and carries no such mark of its own: the trait's does not bind it", d.Trait, d.Name, marks(promises(d.Attrs)))
	}
}

// promises are the marks of a function that say it ends or never panics.
func promises(attrs []string) []string {
	var out []string
	for _, a := range attrs {
		if a == "never_panics" || strings.HasPrefix(a, "total") {
			out = append(out, a)
		}
	}
	return out
}

func marks(attrs []string) string {
	var out []string
	for _, a := range attrs {
		out = append(out, "#["+a+"]")
	}
	return strings.Join(out, " ")
}

// ---- the binders of a clause -----------------------------------------------------

var (
	lambda     = regexp.MustCompile(`λ\s+([^\s.()]+(?:\s+[^\s.()]+)*)\.`)
	lets       = regexp.MustCompile(`\blet\s+([^\s=:(]+)\s*[:=]`)
	quantifier = regexp.MustCompile(`[(⦃]\s*([^\s():]+(?:\s+[^\s():]+)*)\s*:`)
)

// readBinders reads a clause's binders — its λs, its lets and its
// quantifiers — for one that takes the name of a parameter or of the result.
// A clause is AnTT, and nothing refuses that: the name is then the binder's,
// and what reads as the parameter is not it.
func (c *Crate) readBinders(fn *rattle.Fn, params []string, t rattle.Tok) {
	text := rattle.Squeeze(rattle.Blank([]byte(t.Text)))
	seen := map[string]bool{}
	for _, re := range []*regexp.Regexp{lambda, lets, quantifier} {
		for _, m := range re.FindAllStringSubmatch(text, -1) {
			for _, b := range strings.Split(m[1], " ") {
				what := ""
				switch {
				case b == "result":
					what = "the result"
				case stringIn(b, params):
					what = "the parameter `" + b + "`"
				}
				if what != "" && !seen[b] {
					seen[b] = true
					c.found("shadow", fn, c.file(fn), t.Line, "binds `%s` again, so in `%s` that name is not %s", b, clauseLine(t), what)
				}
			}
		}
	}
}

// ---- patterns -------------------------------------------------------------------

// readPatterns reads a clause's text for a pattern that binds where it seems
// to compare. A pattern is the arm of an `elim` or what a `let` binds. At
// its head a name is the constructor it matches; in its arguments a name that
// is a constant, a variant or a parameter binds a new variable, as a literal
// with a suffix, a sign or quotes does, as does a path with `::`. In either
// place a name with an operator joined to it is one variable.
func (c *Crate) readPatterns(fn *rattle.Fn, names known, params []string, text string, line int) {
	for _, p := range rattle.Patterns(rattle.Blank([]byte(text))) {
		var wrong []string
		for i, w := range p.Words {
			head := i == 0 || opens(p.Words[i-1]) // the first word of a pattern, or of one nested in brackets
			switch {
			case head && names.consts[w]:
				wrong = append(wrong, fmt.Sprintf("`%s` is a constant, and a pattern compares with `types.%s`", w, w))
			case !head && (names.consts[w] || names.variants[w]):
				wrong = append(wrong, fmt.Sprintf("`%s` is not the constant or the variant of that name", w))
			case !head && len(w) > 1 && stringIn(w, params):
				wrong = append(wrong, fmt.Sprintf("`%s` is not the parameter of that name", w))
			case suffixed.MatchString(w) || signed.MatchString(w) || quoted.MatchString(w):
				wrong = append(wrong, fmt.Sprintf("`%s` is not a number or a character here", w))
			case !head && strings.Contains(w, "::"):
				wrong = append(wrong, fmt.Sprintf("`%s` may not be the variant", w))
			case joined(w):
				wrong = append(wrong, fmt.Sprintf("`%s` is one name, since in AnTT an operator with no spaces around it is part of a name", w))
			}
		}
		if len(wrong) > 0 {
			c.found("pattern", fn, c.file(fn), line, "in the pattern `%s`, %s: each binds a new variable, and the pattern matches anything", strings.Join(p.Words, " "), strings.Join(wrong, "; "))
		}
	}
}

// opens says whether a word opens a bracket.
func opens(w string) bool { return len(w) == 1 && strings.ContainsRune("([{⦃⟨", rune(w[0])) }

var (
	suffixed = regexp.MustCompile(`^[0-9][0-9_]*[iu](8|16|32|64|128|size)$`)
	signed   = regexp.MustCompile(`^-[0-9][0-9_]*$`)
	quoted   = regexp.MustCompile(`^b?'.'$`)
)

// operators are what AnTT reads as an operator, which joins the names around
// it when no space divides them.
const operators = "+×÷*/^-∷≡≢≤≥≠→⊎⨾∗"

// joined says whether a word is a name with an operator joined to it.
func joined(w string) bool {
	op, name := false, false
	for _, r := range w {
		switch {
		case strings.ContainsRune(operators, r):
			op = true
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '\'':
			name = true
		}
	}
	return op && name
}

func stringIn(w string, list []string) bool {
	for _, s := range list {
		if s == w {
			return true
		}
	}
	return false
}

// ---- notes ------------------------------------------------------------------------

// readNotes reads what is true of a contract and for a reader to weigh.
func (c *Crate) readNotes(fn *rattle.Fn, k contract, crateTotal bool) {
	file, line := c.file(fn), fn.Line
	if len(fn.Of("prove")) > 0 {
		c.found("prove", fn, file, fn.Of("prove")[0].Line, "`prove!` is a hint for the generated proof, and no part of any theorem: what has to hold is written in a clause")
	}
	for _, t := range fn.Clauses {
		if t.Word == "ghost" || t.Word == "prove" {
			continue
		}
		for _, w := range rattle.Words(rattle.Blank([]byte(t.Text))) {
			if w == "-" || w == "/" || w == "^" {
				c.found("arith", fn, file, t.Line, "a clause is AnTT: in `%s`, `-` stops at 0, a division by 0 gives 0 and `^` is a power", clauseLine(t))
				break
			}
		}
	}
	if fn.Const && len(k.pre) > 0 {
		c.found("const", fn, file, line, "a `const fn`'s `requires` binds no constant that calls it, and a constant can call an unproved function")
	}
	if bounds(fn) != "" {
		c.found("bounds", fn, file, line, "is generic and marked %s: that holds only if the methods of its bounds have the mark too", bounds(fn))
	}
	if len(k.spec) > 0 && crateTotal {
		c.found("spec", fn, file, k.spec[0].Line, "its `spec` replaces the crate's `#![total]` and `#![never_panics]`: what it says of ending and of panicking is the spec's alone")
	}
	if len(k.always) > 0 {
		for _, p := range fn.Params {
			if strings.Contains(p.Type, "File") {
				c.found("file", fn, file, line, "`always io` says nothing of the `%s` it is given: one that allows no IO may still close it", p.Type)
			}
		}
	}
}

// bounds is the mark a generic function with bounded type parameters carries,
// `#[total]` or `#[never_panics]`, or "".
func bounds(fn *rattle.Fn) string {
	if !generic(fn) {
		return ""
	}
	for _, mark := range []string{"total", "never_panics"} {
		if marked(fn.Attrs, mark) {
			return "#[" + mark + "]"
		}
	}
	return ""
}

// generic says whether a function's type parameters have bounds, read
// between the `<` after its name and the `>` that closes them.
func generic(fn *rattle.Fn) bool {
	_, rest, found := strings.Cut(fn.Signature, "fn "+fn.Name+"<")
	if !found {
		return false
	}
	depth := 0 // inside the type parameters
	for _, r := range rest {
		switch r {
		case '<':
			depth++
		case '>':
			if depth == 0 {
				return false // the list closed with no bound in it
			}
			depth--
		case ':':
			if depth == 0 {
				return true
			}
		case '(':
			return false
		}
	}
	return false
}

// speaks says whether any of the texts names a word: the word itself, a path
// that begins with it, as `v.new` begins with `v`, or what the compiler
// derives from it, as `result-model` derives from `result`.
func speaks(texts []rattle.Tok, word string) bool {
	for _, t := range texts {
		if speaksText(t.Text, word) {
			return true
		}
	}
	return false
}

// givesWhole says whether an `ensures` says all of what a `&mut` becomes: a
// conjunct `v.new ≡ ..`. Such a clause need not cite the earlier value, since
// the new one is given whole; a clause that says one thing of `v.new` and
// nothing of `v.old` says nothing about the rest of the earlier contents.
func givesWhole(texts []rattle.Tok, v string) bool {
	for _, t := range texts {
		ws := rattle.Words(rattle.Blank([]byte(t.Text)))
		for i, w := range ws {
			if w != v+".new" {
				continue
			}
			before, after := "", ""
			if i > 0 {
				before = ws[i-1]
			}
			if i+1 < len(ws) {
				after = ws[i+1]
			}
			if after == "≡" && stringIn(before, []string{"", "×", "(", "→"}) || before == "≡" && stringIn(after, []string{"", "×", ")"}) {
				return true
			}
		}
	}
	return false
}

// sameBothSides says whether a clause is `a ≡ a`.
func sameBothSides(ws []string) bool {
	return len(ws) == 3 && ws[1] == "≡" && ws[0] == ws[2]
}
