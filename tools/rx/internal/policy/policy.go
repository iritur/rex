// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package policy holds the checks that hold the tree to its rules.
//
// A check reads files and says what is wrong, as findings. Nothing here knows
// what depends on what: that is Bazel's, and a check that re-derived the
// dependency graph from sources would be a second opinion that could differ
// from the build's. Each check is listed in the registry with what it answers
// in F's `xtask`, so that a check rex has not written yet is a row somebody
// can see and not a silence somebody has to notice.
package policy

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
	"strings"

	"example.invalid/rex/tools/rx/internal/audit"
	"example.invalid/rex/tools/rx/internal/base"
	"example.invalid/rex/tools/rx/internal/syntax"
)

// A Finding is one thing wrong at one place.
type Finding struct {
	Path string
	Line int    // 1-based; 0 when the finding is about a file or the tree
	Rule string // the check's name, without `lint-`
	Msg  string
}

// String is how a finding is written: a place a editor can open, then the reason.
func (f Finding) String() string {
	switch {
	case f.Line > 0:
		return fmt.Sprintf("%s:%d: %s", f.Path, f.Line, f.Msg)
	case f.Path != "":
		return fmt.Sprintf("%s: %s", f.Path, f.Msg)
	}
	return f.Msg
}

// Status says where a check stands.
type Status int

const (
	// Ported: written here, and a test shows it failing.
	Ported Status = iota
	// Owed: not written yet, and a task in TODO.md owes it.
	Owed
	// Superseded: nothing to check, because the build or the language does it.
	Superseded
)

func (s Status) String() string {
	switch s {
	case Ported:
		return "ported"
	case Owed:
		return "owed"
	}
	return "superseded"
}

// A Check is one policy check.
type Check struct {
	Name    string
	Summary string
	From    string // the check in F's xtask it answers, or "" when new
	Status  Status
	Owed    string // the task that owes it, when Owed
	Why     string // what stands in its place, when Superseded
	Run     func(*Tree) ([]Finding, error)
}

// Commands is the set of commands `rx` answers to, by name. A claim's
// reproduction command has to name one.
var Commands = map[string]bool{
	"lint": true, "todo": true, "claims": true, "claim": true, "port": true, "doctor": true, "help": true, "audit": true,
}

// Tree is the repository as a check reads it: walked once, read on demand.
type Tree struct {
	Repo  base.Repo
	files []string
	cache map[string][]byte

	audit *audit.Report     // the contracts of the three layers, read once for every check that reads them
	allow []audit.Allowance // and what that allow-list allows
}

// Open walks the repository once.
func Open(repo base.Repo) (*Tree, error) {
	t := &Tree{Repo: repo, cache: map[string][]byte{}}
	err := repo.Walk("", func(p string) error {
		t.files = append(t.files, p)
		return nil
	})
	sort.Strings(t.files)
	return t, err
}

// Files returns every file, in lexical order.
func (t *Tree) Files() []string { return append([]string(nil), t.files...) }

// Under returns the files below a directory.
func (t *Tree) Under(dir string) []string {
	var out []string
	for _, p := range t.files {
		if strings.HasPrefix(p, dir+"/") {
			out = append(out, p)
		}
	}
	return out
}

// WithExt returns the files below a directory whose name ends with one of exts.
func (t *Tree) WithExt(dir string, exts ...string) []string {
	var out []string
	for _, p := range t.Under(dir) {
		for _, ext := range exts {
			if strings.HasSuffix(p, ext) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// Has says whether a repository path exists.
func (t *Tree) Has(p string) bool {
	i := sort.SearchStrings(t.files, p)
	return i < len(t.files) && t.files[i] == p
}

// Read returns a file's bytes, or an error that names the file.
func (t *Tree) Read(p string) ([]byte, error) {
	if data, ok := t.cache[p]; ok {
		return data, nil
	}
	data, err := t.Repo.Read(p)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil, fmt.Errorf("%s is not in the tree", p)
		}
		return nil, err
	}
	t.cache[p] = data
	return data, nil
}

// Code returns a file with its comments and string contents blanked, which is
// what every check reads, so that a word in prose is never taken for code.
func (t *Tree) Code(p string) ([]byte, error) {
	data, err := t.Read(p)
	if err != nil {
		return nil, err
	}
	return syntax.Code(p, data), nil
}

// isCode says whether offset in a file is code and not prose.
func (t *Tree) isCode(p string, offset int) bool {
	code, err := t.Code(p)
	return err == nil && offset < len(code) && code[offset] != ' '
}

// SourceKinds are the extensions of the operating system's code.
var SourceKinds = map[string]bool{".rs": true, ".rt": true}

// Layers are the three directories that hold the operating system's code:
// `kernel/` is the frame and the libraries it links, `user/` the components
// above it, and `host/` the programs that run on the build machine. The same
// three names are what `tools/bazel/crates.bzl` reads to say what a crate may
// depend on, so the directory a file stands in is the policy's first word.
//
// This is an allowlist where F's walkers had lists of what to skip, and four
// of its five forgot a directory (the ones that forgot `.claude` reported
// their findings against four other checkouts).
var Layers = []string{"kernel", "user", "host"}

// inLayer says whether a path stands in one of the layers.
func inLayer(p string) bool {
	for _, layer := range Layers {
		if Top(p) == layer {
			return true
		}
	}
	return false
}

// Sources returns every `.rs` and `.rt` file of the operating system itself.
func (t *Tree) Sources() []string {
	var out []string
	for _, p := range t.files {
		if SourceKinds[Ext(p)] && inLayer(p) {
			out = append(out, p)
		}
	}
	return out
}

// Stray returns the source files that stand in no layer and are not Rattle's
// own test programs under tools/smoke: code no layer says what may depend on.
func (t *Tree) Stray() []string {
	var out []string
	for _, p := range t.files {
		if SourceKinds[Ext(p)] && !inLayer(p) && !strings.HasPrefix(p, "tools/") {
			out = append(out, p)
		}
	}
	return out
}

// Ext returns a path's extension, with its dot.
func Ext(p string) string {
	e := path.Ext(p)
	if strings.HasSuffix(p, ".bazel") {
		return ".bazel"
	}
	return e
}

// Top returns a path's first segment.
func Top(p string) string { return p[:strings.IndexByte(p+"/", '/')] }

// Crate returns the directory of the crate a source file is in. A crate is a
// directory one below its layer, as `kernel/ring`, `kernel/frame` and
// `user/panel` are.
func Crate(p string) string {
	parts := strings.SplitN(p, "/", 3)
	if len(parts) == 3 && inLayer(parts[0]) {
		return parts[0] + "/" + parts[1]
	}
	return parts[0]
}

// LineOf is the 1-based line of an offset.
func LineOf(src []byte, offset int) int {
	return 1 + bytes.Count(src[:min(offset, len(src))], []byte{'\n'})
}

// at reports a finding at the line of a match.
func at(t *Tree, rule, p string, src []byte, offset int, format string, args ...any) Finding {
	return Finding{Path: p, Line: LineOf(src, offset), Rule: rule, Msg: fmt.Sprintf(format, args...)}
}

// lineFindings calls fn with each line of src, with its 1-based number.
func eachLine(src []byte, fn func(n int, line []byte)) {
	n := 1
	for len(src) > 0 {
		i := bytes.IndexByte(src, '\n')
		var line []byte
		if i < 0 {
			line, src = src, nil
		} else {
			line, src = src[:i], src[i+1:]
		}
		fn(n, line)
		n++
	}
}

// Registry is every check, in the order `rx lint` runs them: the ones that
// are written, then the ones that are owed, then the ones with nothing left
// to check. F's `cargo xtask help` lists what each of its checks does; the
// `From` column is what became of each of those here.
func Registry() []Check {
	checks := []Check{
		// --- What is written. ---
		{"lint-determinism", "No direct source of nondeterminism outside the allow-list", "lint-determinism", Ported, "", "", determinism},
		{"lint-licensing", "SPDX headers present; nothing outside third_party/ names an import", "lint-licensing", Ported, "", "", licensing},
		{"lint-frame", "No machine code, foreign interface or link directive outside the trusted base", "lint-unsafe", Ported, "", "", frame},
		{"lint-percpu", "No shared mutable static in the frame outside the two files F names", "lint-percpu", Ported, "", "", percpu},
		{"lint-mutations", "No deliberate defect is on by default", "lint-mutations", Ported, "", "", mutations},
		{"lint-registries", "Every RFC, claim and intent numbers one entry, and every citation names one", "lint-registries", Ported, "", "", registriesCheck},
		{"lint-claims", "Every claim is sound, and every claim a document cites exists", "lint-claims", Ported, "", "", claimsCheck},
		{"lint-snapshot", "records/claims/snapshot.json holds what the registry holds", "lint-snapshot", Ported, "", "", snapshot},
		{"lint-reproduce", "Every claim's reproduction command names an rx command", "lint-reproduce", Ported, "", "", reproduce},
		{"lint-exits", "Every task has one exit (or a cadence), and every need names a task", "lint-exits", Ported, "", "", exits},
		{"lint-debt", "Every owed task has a row in docs/TECHNICAL-DEBT.md", "lint-debt", Ported, "", "", debt},
		{"lint-decomposition", "No XL task without a decomposition, once its epoch is decomposed", "lint-decomposition", Ported, "", "", decomposition},
		{"lint-schedules", "Every scheduled workflow has a job that watches the rest and can say so", "lint-schedules", Ported, "", "", schedules},
		{"lint-gate", "The pull-request gate runs `bazel test //...`, which is what a session runs", "lint-gate", Ported, "", "", gate},
		{"lint-paths", "Every path fits ustar's 100-byte name field", "lint-paths", Ported, "", "", paths},
		{"lint-style", "Every Go file is gofmt-clean", "lint-style", Ported, "", "", style},
		// The public contracts of the three layers, read for the shapes Rattle's compiler takes with no word (internal/audit). An allowance in tools/policy/contracts.toml, with its reason, is the one way one stays out.
		{"lint-contract-result", "A function that returns a value has an `ensures` that says what the value is", "", Ported, "", "", contractCheck("result")},
		{"lint-contract-mut", "A function that takes a `&mut` has an `ensures` that says what it becomes", "", Ported, "", "", contractCheck("mut")},
		{"lint-contract-new", "No clause that speaks of the call names a `&mut`'s last value, which it cannot know", "", Ported, "", "", contractCheck("new")},
		{"lint-contract-starred", "No starred clause names a `&mut`'s `.new`, which is not known there", "", Ported, "", "", contractCheck("starred")},
		{"lint-contract-trivial", "No clause holds of everything, and no precondition of nothing", "", Ported, "", "", contractCheck("trivial")},
		{"lint-contract-pattern", "A pattern's argument compares with a constant or a literal; it binds no variable of that name", "", Ported, "", "", contractCheck("pattern")},
		{"lint-contract-shadow", "No binder in a clause takes a parameter's name", "", Ported, "", "", contractCheck("shadow")},
		{"lint-contract-opaque", "No clause equates the result with a cell, an atomic or a `Weak`", "", Ported, "", "", contractCheck("opaque")},
		{"lint-contract-override", "A method that overrides a default body marked `#[total]` or `#[never_panics]` carries the mark", "", Ported, "", "", contractCheck("override")},
		{"lint-contract-io", "A function that speaks of its IO says with `always io` that it made no other calls", "", Ported, "", "", contractCheck("io")},
		{"lint-contract-main", "A program's `main` states what it promises", "", Ported, "", "", contractCheck("main")},
		{"lint-contract-unconfined", "A program's `main` speaks of its IO or is total", "", Ported, "", "", contractCheck("unconfined")},
		{"lint-contract-macro", "No macro writes a contract, since no reader would see the calls", "", Ported, "", "", contractCheck("macro")},
		{"lint-build-file", "tools/rx/lint/BUILD.bazel is what the registry writes, so no check is left out of `bazel test //...`", "", Ported, "", "", buildFile},

		// --- Owed: not written, and a task owes each. ---
		{"lint-stamp", "The input path reads a clock exactly once", "lint-stamp", Owed, "X2-B02", "", nil},
		{"lint-boundary", "The licence boundary, read from the build's own dependency graph", "lint-boundary", Ported, "", "", boundary},
		{"lint-units", "R03: every public abi field states its unit, its epoch and its zero", "lint-units", Owed, "X2-B01", "", nil},
		{"lint-callbacks", "R05: no interface registers a callback", "lint-callbacks", Owed, "X2-B02", "", nil},
		{"lint-projections", "No projection branches on the text or label role", "lint-projections", Owed, "X7-B03", "", nil},
		{"lint-testing-status", "TESTING-STATUS says what records/claims holds", "lint-testing-status", Ported, "", "", testingStatus},
		{"lint-claim-runs", "Every gating claim is compared to its bounds by some workflow", "lint-claim-runs", Owed, "X5-P01", "", nil},
		{"lint-generations", "Every generation round-trips to a fixpoint", "lint-generations", Owed, "X6-B04", "", nil},
		{"lint-front-end", "The known bugs of Rattle's front end that text can find", "", Owed, "X2-B05", "", nil},
		{"lint-manifests", "Every component manifest fits docs/manifest.md", "lint-manifests", Owed, "X5-B05", "", nil},
		{"lint-components", "The components the tree declares are the ones it builds", "lint-components", Owed, "X5-B05", "", nil},
		{"lint-datapath", "Each zero-copy crate moves bytes in exactly one function", "lint-datapath", Owed, "X5-B07", "", nil},
		{"lint-owed", "Reversal conditions named and not paid, declared as a set", "lint-owed", Ported, "", "", owed},
		{"lint-token-pair", "No Rgb without the Token pair it was checked against", "lint-token-pair", Owed, "X7-B03", "", nil},

		// --- Superseded: the build, the language or a decision does it. ---
		{"lint-arch-tests", "", "lint-arch-tests", Superseded, "", "Rattle has one target. The row comes back the day it has a second (RFC 0011).", nil},
		{"lint-proofs", "", "lint-proofs", Superseded, "", "Every build proves every crate; Kani and Verus have no harness left to compile (RFC 0006).", nil},
		{"lint-remap", "", "lint-remap", Superseded, "", "Bazel builds under a constant exec root, so no path of a checkout reaches an artefact.", nil},
		{"lint-pulls", "", "lint-pulls", Superseded, "", "No job pulls a private image: every image a workflow runs on is public. The row comes back the day one is not.", nil},
	}
	return checks
}

// Find returns the check of a name, with or without its `lint-` prefix.
func Find(name string) (*Check, bool) {
	checks := Registry()
	for i := range checks {
		if checks[i].Name == name || checks[i].Name == "lint-"+name {
			return &checks[i], true
		}
	}
	return nil, false
}

// Run runs every check that is written and reports what each found.
type Result struct {
	Check    Check
	Findings []Finding
	Err      error
}

// RunAll runs every check that is written. A check that cannot read what it
// needs is an error, never an empty pass.
func RunAll(t *Tree) []Result {
	var out []Result
	for _, c := range Registry() {
		if c.Run == nil {
			continue
		}
		findings, err := c.Run(t)
		out = append(out, Result{Check: c, Findings: findings, Err: err})
	}
	return out
}

// Compile assembles a pattern, and panics on one that cannot be: a check's
// patterns are written once, and a typo there is a build failure, not a run.
func Must(pattern string) *regexp.Regexp {
	return regexp.MustCompile(pattern)
}

// LintBuildFile is `tools/rx/lint/BUILD.bazel`, as the registry writes it: one
// Bazel test per check that is written. A check that is a target is run by
// `bazel test //...`; a check that is only a row here is run by nobody.
//
// `rx lint -build-file -write` writes it, and `lint-build-file` fails while
// the file on disk is not this text. The list of checks is in one place, this
// package, as the layer rule keeps the dependency graph in one place, Bazel.
func LintBuildFile() string {
	var b strings.Builder
	b.WriteString("# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n")
	b.WriteString("\"\"\"Written by `rx lint -build-file -write`, never by hand.\n\n")
	b.WriteString("Do not edit: a check is added in tools/rx/internal/policy, and this file is\n")
	b.WriteString("written again. `lint-build-file` fails while what is here is not what the\n")
	b.WriteString("registry writes, so a check cannot be left out of `bazel test //...` unnoticed.\n")
	b.WriteString("\"\"\"\n\n")
	b.WriteString("load(\"//tools/bazel:lint.bzl\", \"rx_lint\")\n\n")
	var tests []string
	for _, c := range Registry() {
		if c.Status != Ported {
			continue
		}
		fmt.Fprintf(&b, "# %s\nrx_lint(\n    name = %q,\n    command = %q,\n)\n\n", c.Summary, c.Name[len("lint-"):], "lint "+c.Name[len("lint-"):])
		tests = append(tests, fmt.Sprintf("%q", ":"+c.Name[len("lint-"):]))
	}
	fmt.Fprintf(&b, "test_suite(\n    name = \"all\",\n    tests = [%s],\n)\n", "\n        "+strings.Join(tests, ",\n        ")+",\n    ")
	return b.String()
}
