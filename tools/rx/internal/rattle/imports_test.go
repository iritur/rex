// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"maps"
	"slices"
	"testing"
)

// A `ghost { .. };` holds one AnTT import and serves all of the file, module,
// trait or impl that it is in (Rattle, reference: Imports). The audit found
// that this reader took it for no clause at all, so a name a clause had
// imported was followed nowhere.
func TestReaderGivesEachFunctionItsGhostImports(t *testing.T) {
	f, err := Parse([]byte(`
ghost { from Rattle.core.specs.Unsafe.Memory use bytes_at };

pub fn file_level(p: *const u8) -> usize
    requires* { bytes_at p 64 }
{
    0
}

mod wire {
    ghost { from Rattle.app.specs.Heap {m + 1} T use Owns };

    pub fn sized() -> usize
        requires { Owns }
    {
        0
    }
}

pub struct Pool;

impl Pool {
    ghost { use Rattle.core.specs.Traits.Cmp as ordering };

    pub fn rank(&self) -> u8
        requires { ordering self.now }
    {
        0
    }
}
`), "src/lib.rt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Imports) != 1 {
		t.Errorf("the file's own import blocks: %d, want 1", len(f.Imports))
	}
	// Each function sees the blocks it stands in, the innermost first.
	for _, c := range []struct {
		fn   string
		want []Import
	}{
		{"file_level", []Import{{Path: "Rattle.core.specs.Unsafe.Memory", Names: map[string]string{"bytes_at": "bytes_at"}}}},
		{"sized", []Import{
			{Path: "Rattle.app.specs.Heap", Names: map[string]string{"Owns": "Owns"}}, // with its levels and terms
			{Path: "Rattle.core.specs.Unsafe.Memory", Names: map[string]string{"bytes_at": "bytes_at"}},
		}},
		{"rank", []Import{
			{Path: "Rattle.core.specs.Traits.Cmp", Names: map[string]string{"ordering": ""}, Module: true},
			{Path: "Rattle.core.specs.Unsafe.Memory", Names: map[string]string{"bytes_at": "bytes_at"}},
		}},
	} {
		fn := fnOf(f, c.fn)
		if fn == nil {
			t.Fatalf("%s was not read", c.fn)
		}
		var got []Import
		for _, g := range fn.Imports {
			got = append(got, ReadImports(g.Text)...)
		}
		if !slices.EqualFunc(got, c.want, func(a, b Import) bool {
			return a.Path == b.Path && a.Module == b.Module && maps.Equal(a.Names, b.Names)
		}) {
			t.Errorf("%s's imports are %+v, want %+v", c.fn, got, c.want)
		}
	}
	if got := fnOf(f, "file_level").Signature; got != "pub fn file_level(p: *const u8) -> usize" {
		t.Errorf("the import block got into the signature: %q", got)
	}
}

// A `prove!` is a clause of its own, and a hint for the generated proof: it
// is no part of a contract.
func TestReaderTakesAProveForWhatItIs(t *testing.T) {
	f, err := Parse([]byte(`
pub fn hint(x: u8) -> u8
    prove! { specs.holds x }
{
    x
}

pub fn told(x: u8) -> u8
    prove! { specs.holds x }
    ensures { result ≡ x }
{
    x
}

pub fn prove(x: u8) -> u8 {
    let proved = prove_inner(x);
    proved
}
`), "src/lib.rt", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ fn, text string }{{"hint", "specs.holds x"}, {"told", "specs.holds x"}} {
		got := fnOf(f, c.fn).Of("prove")
		if len(got) != 1 || string(Squeeze([]byte(got[0].Text))) != c.text {
			t.Errorf("%s's `prove!` is %+v, want one holding %q", c.fn, got, c.text)
		}
	}
	if fnOf(f, "hint").Contracted() {
		t.Error("a `prove!` alone was taken for a contract")
	}
	if !fnOf(f, "told").Contracted() || f.Internal != 0 {
		t.Errorf("`told` is contracted by its `ensures`, and a name `prove` begins no clause: %+v, %d inside", fnOf(f, "told").Clauses, f.Internal)
	}
}

// A declaration indented by its section is read without the indent, as a
// person would quote it.
func TestReaderReadsADeclarationWithoutItsIndent(t *testing.T) {
	a := ReadAntt([]byte(`mod proofs {𝓁} where
from Rattle.core.proofs use law

mod _ ⦃R : Resources⦄ where
  -- The proof that replaces the compiler's.
  pub main-by_hand : goals.main
  main-by_hand G B x uses _ _ =
      implementing src.main [] (goal_contract main-contract none B x) itself

  pub next-by_hand : goals.next
  next-by_hand G B x uses _ _ = itself
`), "proofs/Lib.antt")
	want := []string{
		"-- The proof that replaces the compiler's.\npub main-by_hand : goals.main\nmain-by_hand G B x uses _ _ =\n    implementing src.main [] (goal_contract main-contract none B x) itself",
		"pub next-by_hand : goals.next\nnext-by_hand G B x uses _ _ = itself",
	}
	if len(a.Decls) != len(want) {
		t.Fatalf("%d declarations, want %d", len(a.Decls), len(want))
	}
	for i, d := range a.Decls {
		if d.Text != want[i] {
			t.Errorf("%s is read as %q, want %q", d.Name, d.Text, want[i])
		}
	}
}
