// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"strings"
	"testing"
)

// wired is a library whose one contract rests on a chain: a constant, a
// definition that imports another file's, its type's model, what the
// invariants give it and a proof by hand. What a reader has to read to trust
// `load` is all of that, and nothing else.
func wired() mem {
	return library(`
ghost { from Rattle.core.specs.Unsafe.Memory use bytes_at };

pub const LIMIT: u8 = 7;

pub struct Record { pub id: u8 }

impl Model for Record {
    ghost Value = { ℕ };
    ghost Record = { λ id. id };
}

pub fn load(module: &[u8]) -> Record
    requires { length module.now ≤ types.LIMIT }
    requires* { bytes_at module-mir 64 share bytes }
    ensures { result ≡ specs.decode (specs.offset module.now) }
    total_if { specs.holds (types.LIMIT) }
{
    Record { id: module[0] }
}

fn inner(entry: &[u8; 64]) -> usize
    requires* { bytes_at entry-mir 64 share bytes }
{
    64
}

pub fn bare() -> u8 {
    0
}
`,
		"t/specs/Lib.antt", `
from Prim.Native.Nat use ℕ
from Rattle.rx_t.specs.Base use base

abbrev pub decode : ℕ → ℕ
decode x = base + x

abbrev pub offset : Bytes → ℕ
offset module = 0

abbrev pub holds : ℕ → Bool
holds n = n < 8
`,
		"t/specs/Base.antt", `
from Prim.Native.Nat use ℕ

abbrev pub base : ℕ
base = 0
`,
		"t/proofs/Invariants.antt", `
mod invariants ⦃this_target : ThisTarget⦄ where
from RattleGenerated.Prelude use ThisTarget
from Rattle.rx_t.crate.given use load-given

-- What a caller gives load.
load = record { limit = 5 }

TREE-size = 1
`,
		"t/proofs/Lib.antt", `
mod proofs {𝓁} ⦃this_target : ThisTarget⦄ where
from Rattle.core.proofs.Unsafe.Memory use bytes_at_law

mod _ ⦃R : Resources⦄ where
  pub load-by_hand : goals.load
  load-by_hand G B g uses met _ =
      implementing src.load [] (goal_contract load-contract none B g)
        (known_by G B.callees goals.load-uses uses) bytes_at_law refl itself

  pub inner-by_hand : goals.inner
  inner-by_hand G B g uses met _ =
      implementing src.inner [] (goal_contract inner-contract none B g) itself
`,
	)
}

func TestAContractIsReadWithWhatItRestsOn(t *testing.T) {
	m := wired()
	r := audited(t, m, m.paths())
	c := the(t, r)
	same(t, r.Blocked)
	same(t, listed(c),
		"contract load <- ",
		"model impl Model for Record <- load", // `load` gives a `Record`, whose value a clause reads through its model
		"constant LIMIT <- load",
		"definition decode <- load",
		"definition offset <- load",
		"definition holds <- load",
		"definition base <- decode", // what a cited definition cites itself, read after the contract's own citations
		"invariant load <- load",
		"by-hand load-by_hand <- load",
		"invariant TREE-size <- ", // named after no function: a type's size, the author's to choose
		"by-hand inner-by_hand <- inner (internal)",
	)
	for want, by := range map[string]string{
		"Rattle.core.specs.Unsafe.Memory.bytes_at":      "load",
		"Prim.Native.Nat.ℕ":                             "decode",
		"Rattle.core.proofs.Unsafe.Memory.bytes_at_law": "load-by_hand",
	} {
		if c.External[want] != by {
			t.Fatalf("%s is cited by %q, want %q: %v", want, c.External[want], by, c.External)
		}
	}
	if len(c.External) != 3 {
		t.Fatalf("what is imported and not cited is not listed: %v", c.External)
	}

	// Each item says where it stands and what it says.
	for _, it := range c.Items {
		switch {
		case it.Kind == "contract":
			same(t, strings.Split(it.Text, "\n"),
				"pub fn load(module: &[u8]) -> Record",
				"    requires { length module.now ≤ types.LIMIT }",
				"    requires* { bytes_at module-mir 64 share bytes }",
				"    ensures { result ≡ specs.decode (specs.offset module.now) }",
				"    total_if { specs.holds (types.LIMIT) }",
			)
			if it.File != "t/src/lib.rt" || it.Line != 13 {
				t.Fatalf("the contract stands at %s:%d", it.File, it.Line)
			}
		case it.Name == "load-by_hand" && (it.File != "t/proofs/Lib.antt" || !strings.HasPrefix(it.Text, "pub load-by_hand : goals.load")):
			t.Fatalf("the proof by hand is not shown as written: %s:%d %q", it.File, it.Line, it.Text)
		case it.Name == "load" && it.Kind == "invariant" && !strings.HasPrefix(it.Text, "-- What a caller gives load."):
			t.Fatalf("the invariant is not shown with what its author says of it: %q", it.Text)
		case it.Name == "base" && it.File != "t/specs/Base.antt":
			t.Fatalf("`base` is read in %s", it.File)
		}
	}
	same(t, owed(c), "bare")
	same(t, raised(c))
	same(t, noted(c))
	if c.Internal != 1 || r.Status(nil) != 0 {
		t.Fatalf("internal = %d, status = %d; want 1 and 0. Blocked: %q", c.Internal, r.Status(nil), r.Blocked)
	}
}

// A name in a clause's `types.` is read in the module the compiler makes of
// the source: a constant by its path, a type by its, each variant, and the
// names it makes of each type — its head, its id, its name and its stage.
func TestWhatAClauseNamesInTypesIsReadInTheSource(t *testing.T) {
	m := library(`
pub const LIMIT: u8 = 7;

pub struct Record { pub id: u8 }

pub enum Face { Plain, Marked }

pub mod wire {
    pub struct End { pub at: u8 }
}

ghost { from Rattle.core.specs.Unsafe.Memory use size_of };

pub fn probe(module: &[u8]) -> u8
    requires* { size_of types.Record-head.id }
    requires* { size_of types.wire-End-name }
    requires* { size_of types.Face.Plain }
    requires* { size_of types.Plain }
    requires { types.LIMIT < 8 }
    ensures { result ≡ types.LIMIT }
{
    0
}
`, "t/specs/Lib.antt", "abbrev pub size_of : ℕ → ℕ\nsize_of n = n\n")
	r := audited(t, m, m.paths())
	c := the(t, r)
	same(t, r.Blocked)
	same(t, listed(c),
		"contract probe <- ",
		"type Record <- probe",
		"type End <- probe",
		"constant LIMIT <- probe",
	)
	for _, it := range c.Items {
		switch {
		case it.Name == "Record" && !strings.Contains(it.Text, "-- as types.Record-head.id"):
			t.Fatalf("the type is not shown under the name it was cited by: %q", it.Text)
		case it.Name == "End" && (it.File != "t/src/lib.rt" || !strings.Contains(it.Text, "-- as types.wire-End-name")):
			t.Fatalf("the type of a module is not shown under the name it was cited by: %s %q", it.File, it.Text)
		}
	}
}

// A check that cannot see what it needs fails, and never passes for having
// seen nothing (AGENTS.md, rule 13). The audit is blocked — the exit is 3 —
// by a file it cannot read, a clause it cannot lex, and a name of ours that
// nothing in the tree declares; and by nothing else.
func TestWhatCannotBeReadBlocksTheAudit(t *testing.T) {
	both := func(m mem) func() (Files, []string) {
		return func() (Files, []string) { return m, m.paths() }
	}
	cases := []struct {
		name  string
		files func() (Files, []string)
		says  string // in the line that blocks
	}{
		{"a file it cannot read", func() (Files, []string) {
			m := wired()
			return held{m, "t/specs/Lib.antt"}, m.paths()
		}, "t/specs/Lib.antt: it is not there"},
		{"a clause whose brace is never closed", both(library("pub fn open(x: u8) -> u8\n    requires { x < 10\n{\n    x\n}\n")),
			"never closed"},
		{"a definition nothing declares", both(library("pub fn load() -> u8\n    ensures { result ≡ specs.nosuch }\n{\n    0\n}\n", whole...)),
			"load cites Rattle.rx_t.specs.nosuch, and t/specs/Lib.antt declares no such name"},
		{"the same definition, cited twice", both(library("pub fn one() -> u8\n    ensures { result ≡ specs.nosuch }\n{\n    0\n}\n\npub fn two() -> u8\n    ensures { result ≡ specs.nosuch }\n{\n    0\n}\n", whole...)),
			"one cites Rattle.rx_t.specs.nosuch, and t/specs/Lib.antt declares no such name"},
		{"a constant nothing declares", both(library("pub fn load(x: u8) -> u8\n    requires { x < types.NOSUCH }\n    ensures { result ≡ x }\n{\n    x\n}\n")),
			"load cites types.NOSUCH, and rx_t declares no constant, type or variant of that name"},
		{"a name the compiler makes of a type the crate lacks", both(library("pub fn probe() -> u8\n    requires* { specs.size_of types.Ghost-head.id }\n    ensures { result ≡ 0 }\n{\n    0\n}\n", "t/specs/Lib.antt", "abbrev pub size_of : ℕ → ℕ\nsize_of n = n\n")),
			"probe cites types.Ghost-head.id, and rx_t declares no constant, type or variant of that name"},
		{"a crate of ours that is not in the tree", both(library("ghost { from Rattle.rx_gone.specs use gone };\n\npub fn load() -> u8\n    ensures { result ≡ gone 0 }\n{\n    0\n}\n")),
			"load cites Rattle.rx_gone.specs.gone, and no crate in the tree is named rx_gone"},
		{"two crates of one name", func() (Files, []string) {
			m := library("").with(
				"u/BUILD.bazel", "rx_library(\n    name = \"rx_t\",\n)\n",
				"u/src/lib.rs", "// SPDX-License-Identifier: Apache-2.0 OR MIT\n",
			)
			return m, m.paths()
		}, "two crates are named rx_t: t and u"},
	}
	for _, cc := range cases {
		t.Run(cc.name, func(t *testing.T) {
			files, paths := cc.files()
			r := audited(t, files, paths)
			if len(r.Blocked) != 1 || r.Status(nil) != 3 {
				t.Fatalf("blocked = %q, status = %d; want one line and 3", r.Blocked, r.Status(nil))
			}
			if !strings.Contains(r.Blocked[0], cc.says) {
				t.Fatalf("blocked = %q, want a line saying %q", r.Blocked[0], cc.says)
			}
		})
	}

	// What is Rattle's own, what the compiler writes for a crate, and what the
	// crate declares block nothing.
	m := library(`
ghost { from Rattle.core.specs.Unsafe.Memory use size_of };
ghost { from Rattle.rx_t.crate.given use probe-limit };

pub fn probe(x: u8) -> u8
    requires { x < probe-limit }
    requires* { size_of types.Record-head.id }
    ensures { result ≡ x }
{
    x
}

pub struct Record { pub id: u8 }
`).with("t/specs/Lib.antt", "abbrev pub size_of : ℕ → ℕ\nsize_of n = n\n")
	r := audited(t, m, m.paths())
	same(t, r.Blocked)
	c := the(t, r)
	for _, want := range []string{"Rattle.core.specs.Unsafe.Memory.size_of", "Rattle.rx_t.crate.given.probe-limit"} {
		if c.External[want] != "probe" {
			t.Fatalf("%s is cited by %q: %v", want, c.External[want], c.External)
		}
	}
}

// A trait another crate of ours declares is read where it stands.
func TestATraitIsReadInTheCrateThatDeclaresIt(t *testing.T) {
	m := mem{
		"a/BUILD.bazel": "rx_library(\n    name = \"rx_a\",\n)\n",
		"a/src/lib.rt":  "pub trait Score {\n    fn score(&self) -> u8\n        ensures { result ≡ 7 };\n}\n",
		"b/BUILD.bazel": "rx_library(\n    name = \"rx_b\",\n)\n",
		"b/src/lib.rt":  "pub struct Pair;\n\nimpl rx_a::Score for Pair {\n    fn score(&self) -> u8 {\n        7\n    }\n}\n",
	}
	r := audited(t, m, m.paths())
	same(t, r.Blocked)
	same(t, raised(r.Crate("b")))
	same(t, owed(r.Crate("b")))
	same(t, listed(r.Crate("b")),
		"contract Pair::score <- ",
		"trait Score <- Pair::score",
	)
	if r.Crate("a").Internal != 0 {
		t.Fatal("the trait's method is public where it is declared")
	}
}
