// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"errors"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"example.invalid/rex/tools/rx/internal/rattle"
)

// A mem is a repository a test holds: each path to what it holds.
type mem map[string]string

func (m mem) Read(p string) ([]byte, error) {
	if s, ok := m[p]; ok {
		return []byte(s), nil
	}
	return nil, fs.ErrNotExist
}

// paths is every path of the repository, in the order the audit asks for them.
func (m mem) paths() []string {
	return slices.Sorted(maps.Keys(m))
}

// with returns the repository holding what a list of paths and texts gives.
func (m mem) with(held ...string) mem {
	for i := 0; i+1 < len(held); i += 2 {
		m[held[i]] = held[i+1]
	}
	return m
}

// held is one file: the audit asks for its path, and reading it fails.
type held struct {
	mem
	path string
}

func (h held) Read(p string) ([]byte, error) {
	if p == h.path {
		return nil, errors.New("it is not there")
	}
	return h.mem.Read(p)
}

// audited reads a repository and audits it.
func audited(t *testing.T, files Files, paths []string) *Report {
	t.Helper()
	r, err := Read(files, paths)
	if err != nil {
		t.Fatal(err)
	}
	r.Audit()
	return r
}

// library is a repository of one library, `rx_t`, whose `src/lib.rt` is lib.
// What else it holds is given as a path and its text.
func library(lib string, held ...string) mem {
	return mem{
		"t/BUILD.bazel": "rx_library(\n    name = \"rx_t\",\n    srcs = glob([\"src/*.rt\"]),\n)\n",
		"t/src/lib.rt":  lib,
	}.with(held...)
}

// program is a repository of one program, `rx_t`, whose `src/main.rt` is main.
func program(main string, held ...string) mem {
	return mem{
		"t/BUILD.bazel": "rx_binary(\n    name = \"rx_t\",\n)\n",
		"t/src/main.rt": main,
	}.with(held...)
}

// the is the one crate of a report.
func the(t *testing.T, r *Report) *Crate {
	t.Helper()
	if len(r.Crates) != 1 {
		t.Fatalf("the report has %d crates, each naming itself: %v", len(r.Crates), r.Blocked)
	}
	return r.Crates[0]
}

// paths is what a list of functions or debts is named.
func paths[T any](items []T, name func(T) string) []string {
	var out []string
	for _, it := range items {
		out = append(out, name(it))
	}
	return out
}

// surfaced is what a crate's surface is named, in order.
func surfaced(c *Crate) []string {
	return paths(c.Surface, func(fn *rattle.Fn) string { return fn.Path })
}

// owed is what a crate owes a contract, in order.
func owed(c *Crate) []string {
	return paths(c.Owed, func(d *Debt) string { return d.Path })
}

// listed is what a crate's items are, as `kind name <- by`, in order.
func listed(c *Crate) []string {
	var out []string
	for _, it := range c.Items {
		out = append(out, it.Kind+" "+it.Name+" <- "+it.By)
	}
	return out
}

// raised is what a crate's contracts raised, as `rule function`, in order.
func raised(c *Crate) []string {
	var out []string
	for _, f := range c.Findings {
		out = append(out, f.Rule+" "+f.Function)
	}
	return out
}

// noted is what a crate's contracts raised as notes, as `rule function`.
func noted(c *Crate) []string {
	var out []string
	for _, f := range c.Notes {
		out = append(out, f.Rule+" "+f.Function)
	}
	return out
}

func same(t *testing.T, got []string, want ...string) {
	t.Helper()
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// ---- whose contracts a person has to read ------------------------------------

func TestTheSurfaceIsWhatACallerReads(t *testing.T) {
	m := library(`
pub const LIMIT: u8 = 7;

pub fn given(x: u8) -> u8
    ensures { result ≡ x }
{
    x
}

fn hidden(x: u8) -> u8
    ensures { result ≡ x }
{
    x
}

mod shut {
    pub fn inside() -> u8 { 1 }
}

pub mod open {
    pub fn abroad() -> u8 { 2 }
}

mod through {
    pub fn soon() -> u8 { 3 }
}
pub use through::soon;

mod deep {
    pub mod far {
        pub fn wide() -> u8 { 4 }
    }
}
pub use deep::*;

pub struct Cup;
impl Cup {
    pub fn peek(&self) -> u8 { 5 }
}

struct Key(u8);
impl Key {
    pub fn get(&self) -> u8 { 6 }
}
pub fn key() -> Key { Key(0) }

pub trait Score {
    fn score(&self) -> u8;
}

#[cfg(test)]
mod tests {
    #[test]
    fn proves() -> u8 { 7 }
}
`)
	r := audited(t, m, m.paths())
	c := the(t, r)
	same(t, surfaced(c),
		"given",
		"open::abroad",
		"through::soon",
		"deep::far::wide",
		"Cup::peek",
		"Key::get", // a private type a public function hands out
		"key",
		"Score::score",
	)
	same(t, owed(c), "open::abroad", "through::soon", "deep::far::wide", "Cup::peek", "Key::get", "key", "Score::score")
	if c.Internal != 1 || c.Dialect != 0 {
		t.Fatalf("internal = %d, dialect = %d; want 1 and 0", c.Internal, c.Dialect)
	}
	if got := r.Status(nil); got != 0 {
		t.Fatalf("status = %d with nothing misleading and nothing unread; blocked: %q", got, r.Blocked)
	}
}

func TestAProgramsVerdictIsAboutMain(t *testing.T) {
	m := program(`
struct Tree;

#[total]
fn node() -> Tree
    ensures { true }
{
    Tree
}

#[total]
fn main() -> u8
    ensures { result ≡ 42 }
{
    42
}
`)
	r := audited(t, m, m.paths())
	c := the(t, r)
	same(t, surfaced(c), "main")
	same(t, owed(c))
	if c.Internal != 1 {
		t.Fatalf("internal = %d; want 1, the proof of `node`", c.Internal)
	}
	same(t, raised(c))
}

// A contract is asked for once a file is Rattle's own. A public function
// there that returns or changes something and promises nothing is owed one,
// and is not a finding; in a `.rs` file it is only counted, since Rattle
// takes no contract there (RFC 0005).
func TestWhatIsOwedIsNotWhatMisleads(t *testing.T) {
	m := library(`
pub mod late;

pub fn soon(x: u8) -> u8 {
    x
}

pub fn touch(x: &mut u8) {
    *x += 1;
}

pub fn quiet(x: u8) {}

pub fn kept(x: u8) -> u8
    ensures { result ≡ x }
{
    x
}
`, "t/src/late.rs", "pub fn long(x: u8) -> u8 {\n    x\n}\n")
	r := audited(t, m, m.paths())
	c := the(t, r)
	same(t, owed(c), "soon", "touch")
	if c.Dialect != 1 {
		t.Fatalf("dialect = %d; want 1, `late::long`", c.Dialect)
	}
	if want := "changes what a reference points to and promises nothing"; c.Owed[1].Why != want || c.Owed[1].File != "t/src/lib.rt" || c.Owed[1].Line != 8 {
		t.Fatalf("the debt of `touch` is %+v", c.Owed[1])
	}
	same(t, raised(c))
	if r.Status(nil) != 0 {
		t.Fatalf("status = %d; what is owed fails nothing. Blocked: %q", r.Status(nil), r.Blocked)
	}
}

// ---- the tree ----------------------------------------------------------------

// A dir is a checkout read as a repository.
type dir string

func (d dir) Read(p string) ([]byte, error) {
	return os.ReadFile(filepath.Join(string(d), filepath.FromSlash(p)))
}

// tree is every path under a directory of a checkout that the audit reads.
func tree(t *testing.T, root string, under ...string) []string {
	t.Helper()
	var paths []string
	for _, r := range under {
		err := filepath.WalkDir(filepath.Join(root, filepath.FromSlash(r)), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			switch filepath.Base(p) {
			case "BUILD.bazel":
				paths = append(paths, filepath.ToSlash(p[len(root)+1:]))
				return nil
			}
			switch filepath.Ext(p) {
			case ".rt", ".rs", ".antt":
				paths = append(paths, filepath.ToSlash(p[len(root)+1:]))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	sort.Strings(paths)
	return paths
}

// checkout is the root of the repository the test stands in, or "".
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

// The three crates Rattle proves this tree's toolchain with are read as
// Rattle's own documentation reads them: `c`'s verdict is about `main`, `b`'s
// methods inherit what `a`'s trait declares, and each contract rests on what
// it cites.
func TestTheSmokeCratesAreRead(t *testing.T) {
	root := checkout(t)
	if root == "" {
		t.Skip("the checkout is not around the test")
	}
	files := dir(root)
	r := audited(t, files, tree(t, root, "tools/smoke/a", "tools/smoke/b", "tools/smoke/c"))
	if len(r.Blocked) > 0 {
		t.Fatalf("blocked: %q", r.Blocked)
	}
	if len(r.Crates) != 3 || r.Crates[0].Name != "rx_smoke_a" || r.Crates[1].Name != "rx_smoke_b" || r.Crates[2].Name != "rx_smoke_c" {
		t.Fatalf("the crates read are %v", paths(r.Crates, func(c *Crate) string { return c.Name }))
	}
	a, b, c := r.Crates[0], r.Crates[1], r.Crates[2]

	same(t, surfaced(a), "Score::score", "best", "max", "Tally::new", "Tally::count", "ready")
	// What is Rattle's own is named as its import writes it, and left alone.
	for want, by := range map[string]string{"std.Bool.cond": "larger", "native.Bool.ltb": "larger", "Prim.Native.Nat.ℕ": "larger"} {
		if a.External[want] != by {
			t.Fatalf("%s is cited by %q, want %q: %v", want, a.External[want], by, a.External)
		}
	}
	same(t, raised(a))
	same(t, noted(a), "ends Score::score")

	// `Pair::score` is held to what `Score` declares in `a`, which is read there.
	same(t, surfaced(b), "Pair::new", "Pair::score", "Pair::drop", "baseline")
	same(t, raised(b))
	inherited := false
	for _, it := range b.Items {
		if it.Kind == "contract" && it.Name == "Pair::score" {
			inherited = strings.Contains(it.Text, "ensures { result ≡ value self.now }  <- Score")
		}
	}
	if !inherited {
		t.Fatalf("the contract of `Pair::score` does not show what `Score` declares: %q", listed(b))
	}

	same(t, surfaced(c), "main")
	same(t, raised(c))
	same(t, noted(c))
	// `node`, and `Tree::score`, which inherits what `a`'s trait declares.
	if c.Internal != 2 {
		t.Fatalf("internal = %d; want 2, `node` and `Tree::score`", c.Internal)
	}
	if r.Status(nil) != 0 {
		t.Fatalf("status = %d", r.Status(nil))
	}
}
