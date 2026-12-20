// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package audit reads a crate's contracts as a person has to: what a verdict
// rests on, and where a contract says less than it seems to.
//
// A proof shows that the code meets its contracts. It cannot show that the
// contracts ask for the right thing, so REVIEW.md has a person read each one.
// What that person needs is a list — the public contracts, and every
// definition, constant, model and invariant they rest on — and a pointer at
// the contracts that Rattle's own threat model says read as more than they
// say. Both are made here, from the text and by Rattle's grammar.
//
// Nothing here proves or builds. A clean audit says each contract was read
// for what it cites and for the shapes that mislead; it does not say the
// proofs pass, which is the build's to say.
//
// The audit fails when it cannot read (AGENTS.md, rule 13). A file it cannot
// lex, or a name a contract cites in a crate of ours that is not in the tree,
// is reported and the exit is 3: never a list with a hole in it and a pass.
package audit

import (
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"sort"
	"strings"

	"example.invalid/rex/tools/rx/internal/rattle"
)

// Files is where the audit reads: a repository path to its bytes.
type Files interface {
	Read(p string) ([]byte, error)
}

// A Spec is one `.antt` file of a crate, with the name a clause knows its
// module by.
type Spec struct {
	Rel    string // from the crate's directory, as `specs/Lib.antt`
	Module string // as a clause names it, `Rattle.rx_abi.specs`
	File   *rattle.Antt
}

// A Crate is one crate of the tree, read for its contracts.
type Crate struct {
	Dir   string // where it stands, as `kernel/abi`
	Name  string // as a program names it, `rx_abi`
	Root  string // `src/lib.rs`, `src/main.rt`: a crate is a directory with one
	Files []*rattle.File
	Specs []*Spec

	Mods     map[string]bool // every module the crate declares -> whether it is `pub`
	Exports  []string        // every name a `pub use` gives
	Globs    []string        // every module a `pub use m::*` gives
	Consts   []*rattle.Const
	Types    []*rattle.Type
	Ghosts   []*rattle.Ghost
	Variants []string
	Macros   []*rattle.Macro
	At       map[any]string // each function, type, constant, ghost member and macro -> the file it was read in

	Surface  []*rattle.Fn      // the public functions: of `.rt` files, where a contract can be written, and of `.rs`
	Internal int               // the contracts the proofs check against their callers
	Items    []*Item           // what to read: the contracts, then what they cite
	External map[string]string // what they cite in Rattle's own library -> the first to cite it
	Findings []*Finding        // where a contract says less than it seems to
	Notes    []*Finding        // what a reader should know and no rule holds
	Owed     []*Debt           // public functions of `.rt` that return or change something and promise nothing
	Dialect  int               // those still in `.rs`, where Rattle takes no contract (RFC 0005)
	Unread   []string          // what could not be read, each naming its place

	r *Report // the report the crate was read in
}

// A Debt is a public function that returns or changes something and promises
// nothing. It is not a finding: a contract is asked for once a file is
// Rattle's own (RFC 0005), and until then there is nothing here that misleads.
// It is the queue the contract work draws from.
type Debt struct {
	Path string // the function's path
	File string
	Line int
	Why  string // what it does that no contract speaks of
}

// Program says whether the crate is a program, whose verdict is about `main`.
func (c *Crate) Program() bool {
	return strings.HasSuffix(c.Root, "/main.rs") || strings.HasSuffix(c.Root, "/main.rt")
}

// Rattle says whether a file of the crate is `.rt`, where alone a contract
// can be written.
func (c *Crate) Rattle() bool {
	for _, f := range c.Files {
		if strings.HasSuffix(f.Path, ".rt") {
			return true
		}
	}
	return false
}

// A Report is the audit of every crate that was read.
type Report struct {
	Crates []*Crate
	// Blocked names what the audit could not read or could not find. The
	// exit is 3 while it has a line.
	Blocked []string

	files  Files
	byName map[string]*Crate
	keys   map[string]bool // what has been said in Blocked, by what it is
}

// Status is the exit the report calls for: 0 when every contract was read
// and none misleads, 1 when one does and no allowance covers it, 3 when
// something could not be read.
func (r *Report) Status(allow []Allowance) int {
	if len(r.Blocked) > 0 {
		return 3
	}
	for _, c := range r.Crates {
		for _, f := range c.Findings {
			if f.Severity == Warning && !f.Allowed(allow) {
				return 1
			}
		}
	}
	return 0
}

// Read reads every crate among paths: each directory that holds a crate's
// root file, with its sources, its specs and its proofs.
func Read(files Files, paths []string) (*Report, error) {
	r := &Report{files: files, byName: map[string]*Crate{}}
	crates := map[string]*Crate{}
	roots := map[string]bool{}
	for _, p := range paths {
		if dir, rel := place(p); dir != "" && isRoot(rel) {
			roots[dir] = true
		}
	}
	for _, p := range slices.Sorted(slices.Values(paths)) {
		dir, rel := place(p)
		if dir == "" || !roots[dir] || (path.Ext(p) != ".rt" && path.Ext(p) != ".rs" && path.Ext(p) != ".antt" && rel != "BUILD.bazel") {
			continue
		}
		c := crates[dir]
		if c == nil {
			c = &Crate{Dir: dir, Mods: map[string]bool{}, External: map[string]string{}, At: map[any]string{}}
			crates[dir] = c
		}
		src, err := files.Read(p)
		if err != nil {
			c.Unread = append(c.Unread, fmt.Sprintf("%s: %v", p, err))
			continue
		}
		switch {
		case rel == "BUILD.bazel":
			if m := ruleName.FindSubmatch(src); m != nil {
				c.Name = string(m[1])
			}
		case path.Ext(p) == ".antt":
			c.Specs = append(c.Specs, &Spec{Rel: rel, File: rattle.ReadAntt(src, p)})
		default:
			if isRoot(rel) {
				c.Root = rel
			}
			f, err := rattle.Parse(src, p, modules(rel))
			if err != nil {
				c.Unread = append(c.Unread, err.Error())
				continue
			}
			c.Files = append(c.Files, f)
		}
	}
	for _, dir := range slices.Sorted(maps.Keys(crates)) {
		c := crates[dir]
		if c.Name == "" {
			c.Name = "rx_" + strings.ReplaceAll(path.Base(dir), "-", "_")
		}
		for _, s := range c.Specs {
			s.Module = specModule(c.Name, s.Rel)
		}
		c.index()
		if other := r.byName[c.Name]; other != nil {
			r.block("two "+c.Name, "two crates are named %s: %s and %s", c.Name, other.Dir, c.Dir)
		}
		r.byName[c.Name] = c
		r.Crates = append(r.Crates, c)
	}
	return r, nil
}

// block records what the audit could not read or could not find. A thing is
// keyed by what it is: the same missing name, cited by six definitions and
// through two files, is one thing missing, and is said once, by its first
// citer.
func (r *Report) block(key, format string, args ...any) {
	if r.keys == nil {
		r.keys = map[string]bool{}
	}
	if !r.keys[key] {
		r.keys[key] = true
		r.Blocked = append(r.Blocked, fmt.Sprintf(format, args...))
	}
}

// Audit finds whose contracts a person has to read, what they rest on, and
// where they say less than they seem to.
func (r *Report) Audit() {
	for _, c := range r.Crates {
		c.r = r
		for _, u := range c.Unread {
			r.block("unread "+u, "%s", u)
		}
		c.findSurface()
		c.follow(r)
		c.smell()
	}
}

// lost says whether a file of the crate could not be read. A name that is
// not found in a crate with such a file is not said so again: the file is
// the finding, and to name each name it would have declared says nothing.
func (c *Crate) lost() bool { return len(c.Unread) > 0 }

// Crate returns the crate of a directory.
func (r *Report) Crate(dir string) *Crate {
	for _, c := range r.Crates {
		if c.Dir == dir {
			return c
		}
	}
	return nil
}

// place says of a path which crate it is in and where: the crate's directory,
// and the path from there. A path in no crate answers "".
func place(p string) (dir, rel string) {
	if strings.HasSuffix(p, "/BUILD.bazel") || p == "BUILD.bazel" {
		return path.Dir(p), "BUILD.bazel"
	}
	at := strings.Index("/"+p, "/src/")
	for _, folder := range []string{"specs", "proofs", "lemmas"} {
		if i := strings.Index("/"+p, "/"+folder+"/"); i >= 0 && (at < 0 || i < at) {
			at = i
		}
	}
	if at < 0 {
		return "", ""
	}
	return p[:at-1], p[at:] // the marker was looked for with a slash before the path
}

func isRoot(rel string) bool {
	return rel == "src/lib.rs" || rel == "src/lib.rt" || rel == "src/main.rs" || rel == "src/main.rt"
}

// ruleName is the name a crate's rule gives it: `rx_library(name = "rx_abi")`,
// with the arguments on the lines below the call.
var ruleName = regexp.MustCompile(`(?m)^[ \t]*[a-z_]*(?:library|binary)\(\s*name[ \t]*=[ \t]*"([A-Za-z0-9_]+)"`)

// modules is where a source file stands among the crate's modules.
func modules(rel string) []string {
	rel = strings.TrimSuffix(strings.TrimPrefix(rel, "src/"), path.Ext(rel))
	if rel == "lib" || rel == "main" {
		return nil
	}
	mods := strings.Split(rel, "/")
	if mods[len(mods)-1] == "mod" {
		mods = mods[:len(mods)-1]
	}
	return mods
}

// specModule is the name a clause knows a `.antt` file's module by: `specs/`
// is the crate's `specs`, `lemmas/` its `specs.Lemmas` and `proofs/` its
// `crate.proofs`. `Lib` is the folder's own module, and every other file a
// child of it, by the name its folder declares it under — which is its own.
// The one file no folder declares is `proofs/Invariants.antt`, the crate's
// `crate.invariants`.
func specModule(name, rel string) string {
	crate := "Rattle." + name + "."
	if rel == "proofs/Invariants.antt" {
		return crate + "crate.invariants"
	}
	parts := strings.Split(strings.TrimSuffix(rel, ".antt"), "/")
	if parts[len(parts)-1] == "Lib" {
		parts = parts[:len(parts)-1]
	}
	switch parts[0] {
	case "specs":
		crate += "specs"
	case "lemmas":
		crate += "specs.Lemmas"
	default:
		crate += "crate.proofs"
	}
	return strings.Join(append([]string{crate}, parts[1:]...), ".")
}

// index gathers what a clause can name: the crate's modules and what they
// give, its constants, its types, their variants, their ghost members and the
// macros that write contracts — and the file each was read in.
func (c *Crate) index() {
	sort.Slice(c.Files, func(i, j int) bool { return c.Files[i].Path < c.Files[j].Path })
	for _, f := range c.Files {
		for m, pub := range f.Mods {
			c.Mods[m] = pub
		}
		for _, u := range f.Uses {
			c.Exports = append(c.Exports, u.Exports...)
			c.Globs = append(c.Globs, u.Globs...)
		}
		c.Consts = append(c.Consts, f.Consts...)
		c.Types = append(c.Types, f.Types...)
		c.Ghosts = append(c.Ghosts, f.Ghosts...)
		c.Macros = append(c.Macros, f.Macros...)
		for _, t := range f.Types {
			c.Variants = append(c.Variants, t.Variants...)
			c.At[t] = f.Path
		}
		for _, fn := range f.Fns {
			c.At[fn] = f.Path
		}
		for _, v := range f.Consts {
			c.At[v] = f.Path
		}
		for _, g := range f.Ghosts {
			c.At[g] = f.Path
		}
		for _, m := range f.Macros {
			c.At[m] = f.Path
		}
	}
}
