// SPDX-License-Identifier: Apache-2.0 OR MIT

package policy

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"example.invalid/rex/tools/rx/internal/base"
	"example.invalid/rex/tools/rx/internal/registries"
)

// A refusal that cannot be shown to fire is a comment. Every check that is
// written is shown here passing on a whole tree, and failing on a tree that
// broke its rule — and, where the rule has an edge, keeping quiet on the far
// side of it.

// ---- the fixture -------------------------------------------------------------

const (
	licence    = "// SPDX-License-Identifier: Apache-2.0 OR MIT\n\n"
	rattlesOwn = "// Copyright 2026 Anthropic PBC\n// SPDX-License-Identifier: Apache-2.0\n\n"
	theClaim   = "records/claims/0001-boot.toml"
	theIntent  = "records/intent/0001-first"
)

var claimText = `# SPDX-License-Identifier: Apache-2.0 OR MIT

name = "boot"
status = "pending"
milestone = "X0"
statement = "The image reaches its end through the exit device."

[baseline]
system = "F"
notes = "F's claim 0003, inherited"

[owner]
document = "docs/TESTING-STATUS.md"
section = "Nothing is measured"

[workload]
path = "kernel/entry"
repeat = 3
batch = 1

[metrics]
primary = "ns_boot"
secondary = []

[threshold]
ns_boot.max = 33000.0

[hardware]
runner = "class A"
notes = ""

[reproduce]
command = "rx claim boot"

[diagnosis]
slow = "the serial line is slow"
`

var gateWorkflow = `name: ci
on:
  pull_request:
permissions: {}
jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - run: bazel test //...
`

func put(t *testing.T, dir, p, text string) {
	t.Helper()
	full := filepath.Join(dir, filepath.FromSlash(p))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func remove(t *testing.T, dir, p string) {
	t.Helper()
	if err := os.Remove(filepath.Join(dir, filepath.FromSlash(p))); err != nil {
		t.Fatal(err)
	}
}

// todo is a TODO.md in F's grammar. Every check the registry says is owed has
// the task that owes it, taken from the registry at run time; several checks
// may name one task, and a task is written once, because an ID is unique.
// `owedWithout` leaves one of them out, and `extra` is appended as more tasks.
func todo(owedWithout string, extra ...string) string {
	var b strings.Builder
	b.WriteString("# TODO\n\n## X0 — Ground truth\n\n")
	b.WriteString("- [ ] **X0-B01** `S` **The tree checks itself.**\n  *exit:* `bazel test //...` is green.\n")
	b.WriteString("- [x] **X0-B02** `S` **The rules are written.**\n  *exit:* each is shown refusing.\n  *needs:* X0-B01\n")
	b.WriteString("- [~] **X0-B90** `M` **A machine with 32 GiB.**\n  *exit:* nothing; it is owed.\n")
	owed := map[string]bool{}
	for _, c := range Registry() {
		if c.Status == Owed && c.Owed != owedWithout && !owed[c.Owed] {
			owed[c.Owed] = true
			fmt.Fprintf(&b, "- [ ] **%s** `M` **Owes the checks that name it.**\n  *exit:* each is written and shown failing.\n", c.Owed)
		}
	}
	b.WriteString("\n## X0 — Ground truth, continued\n\n")
	for _, e := range extra {
		if !strings.HasPrefix(e, "- [ ] **A-") {
			b.WriteString(e)
		}
	}
	b.WriteString("\n## Always on\n\n- [ ] **A-01** `S` **The list is true.**\n  *cadence:* every session\n")
	for _, e := range extra {
		if strings.HasPrefix(e, "- [ ] **A-") {
			b.WriteString(e)
		}
	}
	return b.String()
}

// green writes a tree on which every written check passes, and returns its
// root.
func green(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	put(t, dir, "MODULE.bazel", "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nmodule(name = \"rex\")\n")
	for _, doc := range []string{"README.md", "AGENTS.md", "CONTRIBUTING.md"} {
		put(t, dir, doc, "The tree is held to RFC 0001 and measures records/claims/0001-boot; F's RFC 0002 said so first.\n")
	}
	put(t, dir, "TODO.md", todo(""))
	put(t, dir, debtPath, "# Technical debt\n\n### 1. A machine with 32 GiB\n\nTask: `X0-B90`.\n\nThe bootstrap's need, on a machine below it.\n")
	put(t, dir, "docs/TESTING-STATUS.md", "# Testing status\n\nrecords/claims holds 1 entry, inherited, pending, unmeasured. RFC 0001 says why.\n")
	put(t, dir, rfcDir+"/0001-names.md", "# RFC 0001: Names\n\n- Status: accepted\n- Date: 2026-12-19\n- Affects: everything\n\n## Decision\n\nOne thing is named once.\n")
	put(t, dir, trustedFile, "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nTRUSTED = struct(packages = [\"//kernel/entry\"], axioms = [], foreign = [])\n")
	put(t, dir, determinismFile, "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n[[allow]]\ntoken  = \"HashMap\"\npath   = \"host/sim\"\nreason = \"a host program is a program with an operating system\"\n")
	put(t, dir, licencesFile, "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n[[package]]\npath    = \"tools/smoke\"\nlicence = \"Apache-2.0\"\nreason  = \"Rattle's own test programs (LICENSING.md)\"\n")
	put(t, dir, "kernel/env/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nrx_library(\n    name = \"rx_env\",\n    deps = [\n        \"//kernel/abi:rx_abi\",\n        \"@rattle//library/std\",\n    ],\n)\n")
	put(t, dir, "tools/smoke/a/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0\n\nrattle_library(\n    name = \"a\",\n    deps = [\"@rattle//library/core\"],\n)\n")
	put(t, dir, lintBuildFile, LintBuildFile())

	put(t, dir, "kernel/env/src/lib.rs", licence+"//! The one door.\n")
	put(t, dir, "kernel/frame/src/percpu.rs", licence+"static SHARD: AtomicUsize = AtomicUsize::new(0);\n")
	put(t, dir, "user/init/src/lib.rs", licence+"//! The first component.\n")
	put(t, dir, "host/sim/src/lib.rs", licence+"use std::collections::HashMap;\n")
	put(t, dir, "tools/smoke/a/src/lib.rt", rattlesOwn)
	put(t, dir, "tools/x.go", licence+"package tools\n\n// Answer is a number.\nconst Answer = 42\n")

	put(t, dir, theClaim, claimText)
	claims, err := registries.ParseClaim(theClaim, []byte(claimText))
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := registries.Snapshot([]registries.Claim{claims})
	if err != nil {
		t.Fatal(err)
	}
	put(t, dir, snapshotPath, string(snapshot))
	put(t, dir, theIntent+"/intent.md", "---\nid: 0001\nstatus: draft\n---\n\n# The first intent\n\nWhat is wanted.\n")
	put(t, dir, theIntent+"/spec.md", "# Specification\n")
	put(t, dir, theIntent+"/plan.md", "# Plan\n")
	put(t, dir, intentDir+"/0000-template/intent.md", "---\nid: 0000\nstatus: draft\n---\n\n# Template\n")
	put(t, dir, ".github/workflows/ci.yml", gateWorkflow)
	return dir
}

func open(t *testing.T, dir string) *Tree {
	t.Helper()
	tree, err := Open(base.Repo{Root: dir})
	if err != nil {
		t.Fatal(err)
	}
	return tree
}

func run(t *testing.T, tree *Tree, name string) []Finding {
	t.Helper()
	c, ok := Find(name)
	if !ok {
		t.Fatalf("no check is named %s", name)
	}
	findings, err := c.Run(tree)
	if err != nil {
		t.Fatalf("%s returned an error where a result was owed: %v", c.Name, err)
	}
	return findings
}

// ---- green -------------------------------------------------------------------

func TestGreenTreePassesEveryWrittenCheck(t *testing.T) {
	tree := open(t, green(t))
	results := RunAll(tree)
	written := 0
	for _, c := range Registry() {
		if c.Status == Ported {
			written++
		}
	}
	if len(results) != written {
		t.Fatalf("RunAll ran %d checks and %d are written: a check that is not run is a check that cannot fail", len(results), written)
	}
	for _, r := range results {
		if r.Err != nil {
			t.Errorf("%s: %v", r.Check.Name, r.Err)
		}
		for _, f := range r.Findings {
			t.Errorf("%s", f)
		}
	}
}

func TestLintBuildFileNamesEveryWrittenCheck(t *testing.T) {
	text := LintBuildFile()
	for _, c := range Registry() {
		if c.Status != Ported {
			continue
		}
		short := c.Name[len("lint-"):]
		if !strings.Contains(text, "name = \""+short+"\"") || !strings.Contains(text, "\":"+short+"\"") {
			t.Errorf("%s has no test and no place in the suite, so `bazel test //...` would not run it", c.Name)
		}
	}
	if n := strings.Count(text, "rx_lint("); n != writtenCount() {
		t.Errorf("the file declares %d tests and %d checks are written", n, writtenCount())
	}
}

func writtenCount() int {
	n := 0
	for _, c := range Registry() {
		if c.Status == Ported {
			n++
		}
	}
	return n
}

// ---- red ---------------------------------------------------------------------

// A mutation breaks one rule and says which check must say so, and where.
type mutation struct {
	check  string
	path   string // the finding's path
	line   int    // and its line, when the check reports one
	msgHas string // and a phrase of its message
	breaks func(t *testing.T, dir string)
	only   bool // no other written check may fire
}

var redCases = []mutation{
	{"determinism", "kernel/env/src/lib.rs", 4, "HashMap", func(t *testing.T, dir string) {
		put(t, dir, "kernel/env/src/lib.rs", licence+"//! The one door.\nuse std::collections::HashMap;\n")
	}, false},
	{"determinism", "host/bench/src/lib.rs", 4, "HashMap", func(t *testing.T, dir string) {
		put(t, dir, "host/bench/src/lib.rs", licence+"//! Another host program.\nuse std::collections::HashMap;\n")
	}, false},

	{"licensing", "kernel/env/src/lib.rs", 1, "Apache-2.0 OR MIT", func(t *testing.T, dir string) {
		put(t, dir, "kernel/env/src/lib.rs", "//! The one door, and no line saying what it is licensed under.\n")
	}, false},
	{"licensing", "tools/smoke/a/src/lib.rt", 1, "Apache-2.0", func(t *testing.T, dir string) {
		put(t, dir, "tools/smoke/a/src/lib.rt", licence)
	}, true},
	{"licensing", "kernel/env/src/lib.rs", 4, "third_party/", func(t *testing.T, dir string) {
		put(t, dir, "kernel/env/src/lib.rs", licence+"//! The one door.\npub const PATH: &str = \"third_party/x\";\n")
	}, false},

	{"boundary", "kernel/env/BUILD.bazel", 7, "whose licence is not ours", func(t *testing.T, dir string) {
		put(t, dir, "kernel/env/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nrx_library(\n    name = \"rx_env\",\n    deps = [\n        \"//kernel/abi:rx_abi\",\n        \"//tools/smoke:sift\",\n    ],\n)\n")
	}, true},

	{"frame", "kernel/ring/src/lib.rs", 3, "asm fn", func(t *testing.T, dir string) {
		put(t, dir, "kernel/ring/src/lib.rs", licence+"pub asm fn halt() {}\n")
	}, false},
	{"frame", "user/init/src/lib.rs", 3, "link directive", func(t *testing.T, dir string) {
		put(t, dir, "user/init/src/lib.rs", licence+"#[link(name = \"c\")]\nextern \"C\" {\n    fn f();\n}\n")
	}, false},
	{"frame", "stray/lib.rs", 0, "none of kernel/", func(t *testing.T, dir string) {
		put(t, dir, "stray/lib.rs", licence+"//! Code in no layer.\n")
	}, true},

	{"percpu", "kernel/frame/src/mem.rs", 3, "Atomic", func(t *testing.T, dir string) {
		put(t, dir, "kernel/frame/src/mem.rs", licence+"static COUNT: AtomicUsize = AtomicUsize::new(0);\n")
	}, true},

	{"mutations", "kernel/env/BUILD.bazel", 5, "mutate-unsafe", func(t *testing.T, dir string) {
		put(t, dir, "kernel/env/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nrx_library(\n    name = \"rx_env\",\n    crate_features = [\"mutate-unsafe\"],\n)\n")
	}, true},

	{"registries", "", 0, "two RFCs are numbered 0001", func(t *testing.T, dir string) {
		put(t, dir, rfcDir+"/0001-again.md", "# RFC 0001: Again\n\n- Status: draft\n")
	}, true},
	{"registries", "README.md", 1, "RFC 0002", func(t *testing.T, dir string) {
		put(t, dir, "README.md", "Held to RFC 0002, which is not a record here.\n")
	}, true},
	{"registries", "", 0, "two intents are numbered 0001", func(t *testing.T, dir string) {
		put(t, dir, intentDir+"/0001-other/intent.md", "---\nid: 0001\nstatus: draft\n---\n\n# Another\n")
	}, true},

	{"reproduce", theClaim, 0, "not an `rx` command", func(t *testing.T, dir string) {
		put(t, dir, theClaim, strings.Replace(claimText, "rx claim boot", "cargo xtask measure boot", 1))
	}, false},
	{"claims", theClaim, 0, "does not start with", func(t *testing.T, dir string) {
		put(t, dir, theClaim, strings.Replace(claimText, "rx claim boot", "cargo xtask measure boot", 1))
	}, false},
	{"claims", "README.md", 1, "0009-nothing", func(t *testing.T, dir string) {
		put(t, dir, "README.md", "Measures records/claims/0009-nothing.\n")
	}, true},

	{"snapshot", snapshotPath, 0, "does not hold", func(t *testing.T, dir string) {
		put(t, dir, snapshotPath, "{}\n")
	}, true},
	{"snapshot", snapshotPath, 0, "is missing", func(t *testing.T, dir string) {
		remove(t, dir, snapshotPath)
	}, true},

	{"reproduce", theClaim, 0, "notacommand", func(t *testing.T, dir string) {
		put(t, dir, theClaim, strings.Replace(claimText, "rx claim boot", "rx notacommand boot", 1))
	}, false},
	{"reproduce", theClaim, 0, "not in the registry", func(t *testing.T, dir string) {
		put(t, dir, theClaim, strings.Replace(claimText, "rx claim boot", "rx claim someone-else", 1))
	}, true},

	{"exits", "TODO.md", 0, "has no exit", func(t *testing.T, dir string) {
		put(t, dir, "TODO.md", todo("", "- [ ] **X0-B03** `S` **A wish.**\n"))
	}, true},
	{"exits", "TODO.md", 0, "has 2 exits", func(t *testing.T, dir string) {
		put(t, dir, "TODO.md", todo("", "- [ ] **X0-B03** `S` **Twice.**\n  *exit:* one.\n  *exit:* two.\n"))
	}, true},
	{"exits", "TODO.md", 0, "needs X3-B01", func(t *testing.T, dir string) {
		put(t, dir, "TODO.md", todo("", "- [ ] **X0-B03** `S` **Blocked by nobody.**\n  *exit:* never.\n  *needs:* X3-B01\n"))
	}, true},
	{"exits", "TODO.md", 0, "carries no cadence", func(t *testing.T, dir string) {
		put(t, dir, "TODO.md", todo("", "- [ ] **A-02** `S` **A rule nobody keeps.**\n"))
	}, true},
	{"debt", "TODO.md", 0, "has no row", func(t *testing.T, dir string) {
		put(t, dir, debtPath, "# Technical debt\n\nNothing is owed.\n")
	}, true},
	{"testing-status", "docs/TESTING-STATUS.md", 0, "says the registry holds", func(t *testing.T, dir string) {
		put(t, dir, "docs/TESTING-STATUS.md", "# Testing status\n\nrecords/claims holds 2 entries, both inherited.\n")
	}, true},
	{"testing-status", "docs/TESTING-STATUS.md", 0, "states no count", func(t *testing.T, dir string) {
		put(t, dir, "docs/TESTING-STATUS.md", "# Testing status\n\nThe registry is the registry. RFC 0001 says why.\n")
	}, true},
	// The two owed mutations rewrite the register, and lint-debt reads the
	// same file from the other direction — the fixture's [~] task loses its
	// row, so debt fires beside owed. Both firing is the honest result, and
	// the owed finding is what this mutation is here to show.
	{"owed", debtPath, 0, "names X9-Z90", func(t *testing.T, dir string) {
		put(t, dir, debtPath, "# Technical debt\n\n### 1. A machine with 32 GiB\n\nTask: `X9-Z90`.\n\nThe bootstrap's need.\n")
	}, false},
	{"owed", debtPath, 0, "names no task", func(t *testing.T, dir string) {
		put(t, dir, debtPath, "# Technical debt\n\n### 1. A machine with 32 GiB\n\nNobody keeps this row.\n")
	}, false},

	{"decomposition", "TODO.md", 0, "is XL", func(t *testing.T, dir string) {
		put(t, dir, "TODO.md", todo("", decomposed(2)...))
	}, true},

	{"schedules", ".github/workflows/nightly.yml", 0, "no job that watches", func(t *testing.T, dir string) {
		put(t, dir, ".github/workflows/nightly.yml", "on:\n  schedule:\n    - cron: '0 3 * * *'\njobs:\n  smoke:\n    runs-on: ubuntu-latest\n    steps:\n      - run: bazel test //tools/smoke:smoke\n  claims:\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo claims\n")
	}, true},

	{"gate", ".github/workflows/ci.yml", 0, "never runs", func(t *testing.T, dir string) {
		put(t, dir, ".github/workflows/ci.yml", strings.Replace(gateWorkflow, "bazel test //...", "bazel build //...", 1))
	}, true},
	{"gate", ".github/workflows", 0, "no workflow opens", func(t *testing.T, dir string) {
		put(t, dir, ".github/workflows/ci.yml", strings.Replace(gateWorkflow, "pull_request:", "push:", 1))
	}, true},

	{"paths", longPath(), 0, "bytes", func(t *testing.T, dir string) {
		put(t, dir, longPath(), "A path a tar cannot write plainly.\n")
	}, false},

	{"style", "tools/x.go", 1, "gofmt", func(t *testing.T, dir string) {
		put(t, dir, "tools/x.go", licence+"package tools\n\nconst  Answer=42\n")
	}, true},
	{"style", "tools/x.go", 1, "does not parse", func(t *testing.T, dir string) {
		put(t, dir, "tools/x.go", licence+"package tools\n\nconst =\n")
	}, true},

	{"build-file", lintBuildFile, 0, "not what the registry writes", func(t *testing.T, dir string) {
		put(t, dir, lintBuildFile, strings.Replace(LintBuildFile(), "small", "medium", 1)+"# a change\n")
	}, true},
	{"build-file", lintBuildFile, 0, "is missing", func(t *testing.T, dir string) {
		remove(t, dir, lintBuildFile)
	}, true},
}

// firstOwed is one task ID the registry says is owed.
func firstOwed() string {
	for _, c := range Registry() {
		if c.Status == Owed {
			return c.Owed
		}
	}
	return ""
}

// decomposed is an epoch whose decide task is done and one XL task with `n`
// tasks extending its ID.
func decomposed(n int) []string {
	out := []string{"- [x] **X1-00** `M` **Take the epoch apart.**\n  *exit:* five tasks extend X1-B20.\n", "- [ ] **X1-B20** `XL` **A big thing.**\n  *exit:* it is done.\n"}
	for i := 0; i < n; i++ {
		out = append(out, fmt.Sprintf("- [ ] **X1-B20%d** `M` **Part %d.**\n  *exit:* the part is done.\n", i, i))
	}
	return out
}

// longPath is a repository path one byte past ustar's name field.
func longPath() string {
	return "docs/" + strings.Repeat("l", 93) + ".md"
}

func TestEveryWrittenCheckCanBeMadeToFail(t *testing.T) {
	covered := map[string]bool{}
	for _, m := range append(slices.Clone(redCases), contractMutations()...) {
		m := m
		t.Run(m.check+"_"+m.msgHas, func(t *testing.T) {
			dir := green(t)
			m.breaks(t, dir)
			tree := open(t, dir)
			var found *Finding
			for _, f := range run(t, tree, m.check) {
				if f.Path == m.path && (m.line == 0 || f.Line == m.line) && strings.Contains(f.Msg, m.msgHas) {
					found = &f
				}
			}
			if found == nil {
				for _, f := range run(t, tree, m.check) {
					t.Logf("what it said: %s", f)
				}
				t.Fatalf("%s did not report %s:%d with %q in the message", m.check, m.path, m.line, m.msgHas)
			}
			covered[m.check] = true

			// Where the rule is the only one the mutation breaks, the
			// check fires for its own reason and not by tripping a neighbour.
			if m.only {
				for _, r := range RunAll(tree) {
					if r.Err != nil {
						t.Errorf("%s: %v", r.Check.Name, r.Err)
						continue
					}
					for _, f := range r.Findings {
						if r.Check.Name != "lint-"+m.check {
							t.Errorf("%s fired too, so the mutation broke more than %s: %s", r.Check.Name, m.check, f)
						}
					}
				}
			}
		})
	}
	for _, c := range Registry() {
		if c.Status == Ported && !covered[c.Name[len("lint-"):]] {
			t.Errorf("%s is written and no mutation makes it fail", c.Name)
		}
	}
}

// ---- the far side of each edge -----------------------------------------------

func TestChecksKeepQuietWhereTheRuleDoesNotReach(t *testing.T) {
	cases := []struct {
		check  string
		change func(t *testing.T, dir string)
	}{
		// A token in prose, or in a string, is not a use of it.
		{"determinism", func(t *testing.T, dir string) {
			put(t, dir, "kernel/env/src/lib.rs", licence+"//! HashMap is named in prose here, and only here.\npub const NOTE: &str = \"HashSet\";\n")
		}},
		// A path into third_party/ in a comment is prose.
		{"licensing", func(t *testing.T, dir string) {
			put(t, dir, "kernel/env/src/lib.rs", licence+"//! third_party/x is named in prose, never named in code.\n")
		}},
		// A package the registry lists may reach another one, and a label of
		// another module is not a link into an import.
		{"boundary", func(t *testing.T, dir string) {
			put(t, dir, "tools/smoke/a/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0\n\nrattle_library(\n    name = \"a\",\n    deps = [\"//tools/smoke/b:b\", \"@rattle//library/core\"],\n)\n")
		}},
		// The trusted base may hold machine code and a foreign interface.
		{"frame", func(t *testing.T, dir string) {
			put(t, dir, "kernel/entry/start.rs", licence+"#[link(name = \"boot\")]\npub asm fn start() {}\nextern \"C\" {\n    fn f();\n}\n")
		}},
		// Only the frame is held to the per-CPU rule, and its named file may.
		{"percpu", func(t *testing.T, dir string) {
			put(t, dir, "kernel/frame/src/mem.rs", licence+"static BYTES: u64 = 0;\n")
			put(t, dir, "kernel/frame/src/percpu.rs", licence+"static SHARD: AtomicUsize = AtomicUsize::new(0);\nstatic MASK: AtomicU32 = AtomicU32::new(0);\n")
		}},
		// F's record is not ours to number; a short-form claim citation
		// resolves; a sizeless token is not a feature.
		{"registries", func(t *testing.T, dir string) {
			put(t, dir, "README.md", "F's RFC 0002 said so first, and nothing here did.\n")
		}},
		{"claims", func(t *testing.T, dir string) {
			put(t, dir, "README.md", "Measures claims/0001, which is records/claims/0001-boot.\n")
		}},
		{"mutations", func(t *testing.T, dir string) {
			put(t, dir, "kernel/env/BUILD.bazel", "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\nrx_library(\n    name = \"rx_env\",\n    crate_features = [\"mutate\"],\n)\n")
		}},
		// Five tasks extending an XL task's ID is a decomposition.
		{"decomposition", func(t *testing.T, dir string) {
			put(t, dir, "TODO.md", todo("", decomposed(5)...))
		}},
		// A scheduled workflow with a job that watches every other and may
		// open an issue is watched.
		{"schedules", func(t *testing.T, dir string) {
			put(t, dir, ".github/workflows/nightly.yml", "on:\n  schedule:\n    - cron: '0 3 * * *'\npermissions: {}\njobs:\n  smoke:\n    runs-on: ubuntu-latest\n    steps:\n      - run: bazel test //tools/smoke:smoke\n  watch:\n    needs: [smoke]\n    if: always()\n    permissions:\n      issues: write\n    runs-on: ubuntu-latest\n    steps:\n      - run: echo watched\n")
		}},
		// A multi-line run with the command on its second line runs it.
		{"gate", func(t *testing.T, dir string) {
			put(t, dir, ".github/workflows/ci.yml", "on: [pull_request]\njobs:\n  test:\n    runs-on: ubuntu-latest\n    steps:\n      - run: |\n          echo starting\n          bazel test //...\n")
		}},
		// A host program's allowance is an allowance.
		{"determinism", func(t *testing.T, dir string) {
			put(t, dir, "host/sim/src/lib.rs", licence+"use std::collections::HashMap;\nuse std::collections::HashSet;\n")
			put(t, dir, determinismFile, "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n[[allow]]\ntoken  = \"HashMap\"\npath   = \"host/sim\"\nreason = \"a host program\"\n\n[[allow]]\ntoken  = \"HashSet\"\npath   = \"host/sim\"\nreason = \"the same\"\n")
		}},
	}
	for _, c := range cases {
		t.Run(c.check, func(t *testing.T) {
			dir := green(t)
			c.change(t, dir)
			for _, f := range run(t, open(t, dir), c.check) {
				t.Errorf("%s fired where the rule does not reach: %s", c.check, f)
			}
		})
	}
}

// ---- an error is not a pass ---------------------------------------------------

func TestAMissingFileIsAnErrorAndNeverAnEmptyPass(t *testing.T) {
	dir := green(t)
	remove(t, dir, "TODO.md")
	tree := open(t, dir)
	for _, name := range []string{"exits", "debt", "decomposition"} {
		c, _ := Find(name)
		findings, err := c.Run(tree)
		if err == nil {
			t.Errorf("%s passed with no findings on a tree with no TODO.md", c.Name)
		}
		if len(findings) != 0 {
			t.Errorf("%s reported findings and an error at once", c.Name)
		}
	}

	dir = green(t)
	remove(t, dir, debtPath)
	tree = open(t, dir)
	if c, _ := Find("debt"); c.Run != nil {
		if _, err := c.Run(tree); err == nil {
			t.Error("lint-debt passed with no debt register to read")
		}
	}

	// The licence registry is the one file lint-boundary asks for by name.
	dir = green(t)
	remove(t, dir, licencesFile)
	tree = open(t, dir)
	if c, _ := Find("boundary"); c.Run != nil {
		if _, err := c.Run(tree); err == nil {
			t.Error("lint-boundary passed with no licence registry to read")
		}
	}

	// A record misnamed is an error and not a file nobody loads.
	dir = green(t)
	put(t, dir, rfcDir+"/12-short.md", "# RFC 12: Short\n")
	tree = open(t, dir)
	if c, _ := Find("registries"); c.Run != nil {
		if _, err := c.Run(tree); err == nil {
			t.Error("lint-registries passed with a record its loader cannot read")
		}
	}

	// A tree that is not a tree at all. A check whose subject is a file it
	// needs owes a finding or an error; a check that reads what is there
	// reads nothing, and may be quiet — but may not lie.
	empty := open(t, t.TempDir())
	for _, r := range RunAll(empty) {
		switch r.Check.Name {
		case "lint-snapshot", "lint-build-file", "lint-gate", "lint-exits", "lint-debt", "lint-decomposition", "lint-testing-status", "lint-owed", "lint-boundary":
			if r.Err == nil && len(r.Findings) == 0 {
				t.Errorf("%s passed on an empty tree", r.Check.Name)
			}
		default:
			if r.Err != nil {
				t.Errorf("%s on an empty tree: %v", r.Check.Name, r.Err)
			}
		}
	}
}
