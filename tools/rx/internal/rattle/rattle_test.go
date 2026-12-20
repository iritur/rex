// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The forms of clause, one function for each, as Rattle's reference lists
// them. The text is ours; the grammar is the reference's.
const eachClause = `#![total]

use std::io::{self, Errno};

pub fn halves(n: u8) -> (u8, u8)
    requires small { n < 100 }
    ensures sum { result.0 + result.1 ≡ n }
    ensures ordered { result.0 ≤ result.1 }
{
    (n / 2, n - n / 2)
}

pub fn below(value: u8) -> u8
    ghost limit: { ℕ }
    requires { value < limit }
    ensures { result < limit }
{
    value
}

pub fn wait(forever: bool)
    total_if { forever ≡ false }
    panics_only_if { ⊥ }
{
    while forever {}
}

pub async fn bump(n: &mut u8)
    requires { n.old < 255 }
    ensures { n.new ≡ n.old + 1 }
    canceled { n.new ≡ n.old }
{
    *n += 1;
}

pub fn greet() -> Result<usize, Errno>
    requires io { io.old ≡ [] }
    always io { specs.Own (λ calls. length calls ≤ 1) io.log }
    ensures io { length io.new ≡ 1 }
{
    io::write(1, b"hi")
}

pub unsafe fn keep(place: *mut u8, size: usize)
    requires* { specs.bytes_at place size }
    ensures* { specs.bytes_at place size }
{}

pub fn quiet(n: u8) -> u8
    ensures { result ≡ n }
    spec { λ run. limited_to (λ _ _. no_effects) this-clauses run }
{
    n
}

pub fn in_a_closure() -> u8
    ensures { result ≡ 2 }
{
    let next = |n: u8| -> u8
        requires { n < 9 }
        ensures { result ≡ n + 1 }
    { n + 1 };
    next(1)
}

pub fn read(p: &Pin<&mut [u8]>, spec: Spec) -> Vec<u8> where Pin<&mut [u8]>: Unpin {
    let ghost = Ghost { ready: true };
    if ghost.ready && matches!(spec, Spec::Rows { ensures: 3 }) { }
    if spec { }
    let rank = (rank("\\", b"") + rank(r##""#"##, b"\"}") + rank(r"\n", br"\"));
    let more = (rank(r#"\", _) + rank(br#""}"#, cr#"a"b"#) + r#"raw"#.len() + c"two \
                       lines".to_bytes());
    let text = "a string over
two lines";
    p.as_mut().to_vec()
}
`

func fnOf(f *File, name string) *Fn {
	for _, fn := range f.Fns {
		if fn.Name == name {
			return fn
		}
	}
	return nil
}

func TestLexReadsEachClauseForm(t *testing.T) {
	f, err := Parse([]byte(eachClause), "src/lib.rt", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Attrs) != 1 || f.Attrs[0] != "total" {
		t.Errorf("the file's inner attributes are %q, want [total]", f.Attrs)
	}
	for _, c := range []struct {
		fn, word, name string
		star           bool
	}{
		{"halves", "requires", "small", false}, {"halves", "ensures", "sum", false}, {"halves", "ensures", "ordered", false},
		{"below", "ghost", "limit", false}, {"below", "requires", "", false}, {"below", "ensures", "", false},
		{"wait", "total_if", "", false}, {"wait", "panics_only_if", "", false},
		{"bump", "requires", "", false}, {"bump", "ensures", "", false}, {"bump", "canceled", "", false},
		{"greet", "requires", "io", false}, {"greet", "always", "io", false}, {"greet", "ensures", "io", false},
		{"keep", "requires", "", true}, {"keep", "ensures", "", true},
		{"quiet", "ensures", "", false}, {"quiet", "spec", "", false},
	} {
		fn := fnOf(f, c.fn)
		var have []Tok
		if fn != nil {
			have = fn.Of(c.word)
		}
		found := false
		for _, h := range have {
			found = found || h.Name == c.name && h.Star == c.star
		}
		if !found {
			t.Errorf("%s has no %s clause named %q: %d of that word", c.fn, c.word, c.name, len(have))
		}
	}
	if n := len(fnOf(f, "halves").Of("ensures")); n != 2 {
		t.Errorf("halves has %d ensures, want 2", n)
	}
	if f.Internal != 2 {
		t.Errorf("%d clauses inside bodies, want 2: the closure's", f.Internal)
	}
	// The last function holds names that are clauses' words and no clause.
	if fn := fnOf(f, "read"); fn == nil || fn.Contracted() || len(fn.Clauses) != 0 {
		t.Errorf("read took a clause from a name: %v", fn)
	}
	if got := fnOf(f, "bump").Params[0]; got.Name != "n" || !got.MutRef || got.Type != "&mut u8" {
		t.Errorf("bump's parameter is %+v", got)
	}
	if got := fnOf(f, "read").Params[0]; got.Name != "p" || got.Type != "&Pin<&mut [u8]>" {
		t.Errorf("read's first parameter is %+v", got.Type)
	}
	if got := fnOf(f, "below"); got.Signature != "pub fn below(value: u8) -> u8" || got.Result != "u8" {
		t.Errorf("below's signature is %q, result %q", got.Signature, got.Result)
	}
	if got := fnOf(f, "read"); !strings.HasSuffix(got.Signature, "where Pin<&mut [u8]>: Unpin") {
		t.Errorf("read's signature is %q", got.Signature)
	}
}

func TestLexRefusesWhatItCannotRead(t *testing.T) {
	if _, err := Lex([]byte("fn f() ensures { ⊤\n{}"), true); err == nil {
		t.Errorf("a clause that never closes was read")
	}
	if _, err := Parse([]byte("fn f() -> u8 { if x { }"), "src/lib.rs", nil); err == nil {
		t.Errorf("a bracket with no pair was read")
	}
}

// checkout is where the tree is, when the test runs inside one: a developer's
// `go test` does, and a test under Bazel sees only what it asks for.
func checkout(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for range 8 {
		if _, err := os.Stat(filepath.Join(dir, "tools/smoke/a/src/lib.rt")); err == nil {
			return dir
		}
		dir = filepath.Dir(dir)
	}
	return ""
}

func TestReaderReadsTheSmokeCrates(t *testing.T) {
	root := checkout(t)
	if root == "" {
		t.Skip("the smoke crates are not around the test")
	}
	for _, c := range []struct {
		crate, file, name, path, prover, result string
		clauses                                 int
	}{
		{"a", "lib", "best", "best", "best", "u8", 3},
		{"a", "lib", "score", "Score::score", "score", "u8", 1},
		{"a", "lib", "new", "Tally::new", "impl-Tally-new", "Tally", 1},
		{"b", "lib", "score", "Pair::score", "impl-Score-for-Pair-T-score", "u8", 2},
		{"b", "lib", "drop", "Pair::drop", "impl-Drop-for-Pair-T-drop", "", 2},
		{"c", "main", "main", "main", "main", "u8", 1},
		{"c", "main", "score", "Tree::score", "impl-Score-for-Tree-score", "u8", 0},
	} {
		src, err := os.ReadFile(filepath.Join(root, "tools/smoke", c.crate, "src", c.file+".rt"))
		if err != nil {
			t.Fatal(err)
		}
		f, err := Parse(src, "src/"+c.file+".rt", nil)
		if err != nil {
			t.Fatalf("%s/%s: %v", c.crate, c.file, err)
		}
		var fn *Fn
		for _, candidate := range f.Fns {
			if candidate.Name == c.name && strings.HasPrefix(candidate.Prover, c.prover) {
				fn = candidate
			}
		}
		if fn == nil {
			names := make([]string, len(f.Fns))
			for i, x := range f.Fns {
				names[i] = x.Prover
			}
			t.Fatalf("%s/%s has no %s among %v", c.crate, c.file, c.prover, names)
		}
		if fn.Prover != c.prover || fn.Path != c.path {
			t.Errorf("the prover writes %s and a person %s, want %s and %s", fn.Prover, fn.Path, c.prover, c.path)
		}
		if len(fn.Clauses) != c.clauses || fn.Result != c.result {
			t.Errorf("%s: %d clauses and result %q, want %d and %q", fn.Prover, len(fn.Clauses), fn.Result, c.clauses, c.result)
		}
	}
}

func TestReaderReadsAntTT(t *testing.T) {
	src := []byte(`-- Copyright nobody
-- SPDX-License-Identifier: Apache-2.0 OR MIT

from Prim.Native.Nat use ℕ
from std.Bool use cond

-- The larger of two.
abbrev pub larger : ℕ → ℕ → ℕ
larger x y = cond (ltb x y) y x

data List (A : Type) where
  [] : List A
  ◌∷◌ : A → List A → List A

from Rattle.rx_a.crate.given use
    one-given,
    two as second

use Rattle.core.specs.Text as text

mod _ ⦃R : Resources⦄ where
  pub held : ℕ
  held = 1
`)
	a := ReadAntt(src, "specs/Lib.antt")
	if len(a.Decls) != 3 || a.Decls[0].Name != "larger" || a.Decls[0].Kind != "abbrev" || a.Decls[1].Name != "List" || a.Decls[2].Name != "held" {
		for _, d := range a.Decls {
			t.Logf("decl %s %s at %d-%d", d.Kind, d.Name, d.Line, d.End)
		}
		t.Fatalf("the declarations are not larger, List and held")
	}
	if a.Decls[0].Line != 8 || a.Decls[0].End != 9 || !strings.HasPrefix(a.Decls[0].Text, "-- The larger") {
		t.Errorf("larger is lines %d to %d, text %q", a.Decls[0].Line, a.Decls[0].End, a.Decls[0].Text)
	}
	if got := strings.Join(a.Decls[1].Constructors, " "); got != "[] ◌∷◌" {
		t.Errorf("List's constructors are %q", got)
	}
	if len(a.Imports) != 4 || a.Imports[2].Module || a.Imports[2].Names["second"] != "two" || a.Imports[2].Names["one-given"] != "one-given" || a.Imports[2].Line != 15 || !a.Imports[3].Module || a.Imports[3].Names["text"] != "" {
		for _, i := range a.Imports {
			t.Logf("import at %d: %s %v module=%v", i.Line, i.Path, i.Names, i.Module)
		}
		t.Errorf("the imports are not the four written")
	}
	pats := Patterns([]byte("elim known.if-x-y.branch [ inl way ↦ grind | inr way ↦ grind ]"))
	if len(pats) != 2 || strings.Join(pats[0].Words, " ") != "inl way" {
		t.Errorf("the arms' patterns are %+v", pats)
	}
	if got := Words([]byte("λ count. count (specs.larger x.new)")); strings.Join(got, " ") != "λ count count ( specs.larger x.new )" {
		t.Errorf("the words are %q", got)
	}
}
