// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"slices"
	"strings"
	"testing"
)

// the whole of a contract's promises, written once for each fixture below
const spec = "t/specs/Lib.antt"

var whole = []string{spec, "abbrev pub whole : Bytes → Bool\nwhole bytes = true\n"}

// A contractCase is one contract and what reading it raises. Each weak one
// is a shape Rattle's compiler takes with no word, and that its own
// documentation warns of; each strong one says what the rule asks.
type contractCase struct {
	name    string
	source  string
	program bool
	raises  []string // `rule function`, in the order read; none when empty
	says    string   // in the message of the first finding
}

var contracts = []contractCase{
	{"a function that returns a value and says only what it takes",
		"pub fn pick(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n",
		false, []string{"result pick"}, "returns a value, and no `ensures` says what it is"},
	{"the same, saying what the value is",
		"pub fn pick(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n",
		false, nil, ""},
	{"a function whose only promise is a starred clause about memory",
		"pub fn view(entry: &[u8; 64]) -> &[u8]\n    requires* { specs.whole entry-mir }\n    ensures* { specs.whole entry-mir }\n{\n    &entry[..]\n}\n",
		false, []string{"result view"}, "in starred clauses"},
	{"a function whose starred clause says what the value is",
		"pub fn size() -> usize\n    ensures* { result ≡ 64 }\n{\n    64\n}\n",
		false, nil, ""},
	{"a function that may change a reference and says only what it takes",
		"pub fn bump(x: &mut u8)\n    requires { *x < 255 }\n{\n    *x += 1;\n}\n",
		false, []string{"mut bump"}, "can change what `x` points to, and no `ensures` says what it becomes"},
	{"the same, saying what it becomes",
		"pub fn bump(x: &mut u8)\n    ensures { x.new ≡ x.old + 1 }\n{\n    *x += 1;\n}\n",
		false, nil, ""},
	{"a function that says only what a reference was",
		"pub fn keep(x: &mut u8)\n    ensures { x.old < 255 }\n{\n}\n",
		false, []string{"mut keep"}, "no `ensures` says what it becomes"},
	{"a function that lends a reference out of one",
		"pub fn at(x: &mut [u8], i: usize) -> &u8\n    requires { i < length x.old }\n    ensures { result ≡ x.old.index i }\n{\n    &x[i]\n}\n",
		false, nil, ""},
	{"a function that gives the whole of what a reference becomes",
		"pub fn set(x: &mut u8, into: u8)\n    ensures { x.new ≡ into }\n{\n    *x = into;\n}\n",
		false, nil, ""},
	{"an `ensures` that holds of everything",
		"pub fn pass(x: u8) -> u8\n    ensures { ⊤ }\n{\n    x\n}\n",
		false, []string{"result pass", "trivial pass"}, "returns a value"},
	{"an `ensures` that is `x ≡ x`",
		"pub fn same(x: u8) -> u8\n    ensures { x ≡ x }\n{\n    x\n}\n",
		false, []string{"result same", "trivial same"}, "returns a value"},
	{"a precondition that holds of nothing",
		"pub fn never(x: u8)\n    requires { ⊥ }\n{\n}\n",
		false, []string{"trivial never"}, "holds of nothing"},
	{"a pattern that binds the constant it seems to compare with",
		"pub const LIMIT: u8 = 7;\n\npub fn holds(x: Option<u8>) -> bool\n    ensures { elim result [ Some LIMIT ↦ true | None ↦ false ] }\n{\n    x.is_some()\n}\n",
		false, []string{"pattern holds"}, "`LIMIT` is not the constant or the variant of that name"},
	{"the same, comparing",
		"pub const LIMIT: u8 = 7;\n\npub fn holds(x: Option<u8>) -> bool\n    ensures { elim x [ Some it ↦ result ≡ (it ≡ types.LIMIT) | None ↦ false ] }\n{\n    x.is_some()\n}\n",
		false, nil, ""},
	{"a precondition on what a reference becomes",
		"pub fn poke(x: &mut u8)\n    requires { x.new > 0 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new poke"}, "a precondition that speaks of `x.new`"},
	{"the same, on what it is",
		"pub fn poke(x: &mut u8)\n    requires { x.old > 0 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, nil, ""},
	{"a precondition that reaches what a reference becomes through brackets",
		"pub fn poke(x: &mut u8)\n    requires { ( x ).new > 0 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new poke"}, "through brackets"},
	{"a precondition that compares the whole reference",
		"pub fn poke(x: &mut u8, y: &u8)\n    requires { x ≡ y }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new poke"}, "compares the whole reference"},
	{"a precondition that hands a reference to a bound's own precondition",
		"pub fn apply<F: Fn(&mut bool)>(change: &F, flag: &mut bool)\n    requires { F-Fn.pre change.now flag }\n    ensures { F-Fn.post change.now flag tt }\n{\n    change(flag)\n}\n",
		false, nil, ""},
	{"the same, of another reference than the one handed",
		"pub fn apply<F: Fn(&mut bool)>(change: &F, flag: &mut bool, other: &mut bool)\n    requires { F-Fn.pre change.now other }\n    ensures { F-Fn.post change.now other tt }\n{\n    change(other)\n}\n",
		false, []string{"mut apply"}, "can change what `flag` points to"},
	// The two shapes Rattle's check of the text misses, by each of which the
	// compiler gave its verdict to this contract on a function with an empty
	// body (smell.go, before `read`).
	{"a precondition that reads a pinned reference's last value",
		"pub fn poke(x: &pin mut u8)\n    requires { x.new > 0 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new poke"}, "a precondition that speaks of `x.new`"},
	{"a precondition that reads a last value behind a string that holds `--`",
		"pub fn poke(x: &mut u8)\n    requires { ((λ (s : String). s ≡ s) \"a--b\") × (x.new > 0) }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new poke"}, "a precondition that speaks of `x.new`"},
	{"a starred clause that names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    requires* { length x.new ≡ 64 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"starred keep"}, "names `x.new` in a starred clause"},
	{"an `always io` that names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    requires io { io.old ≡ [] }\n    always io { length x.new ≡ 64 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"starred keep"}, "names `x.new` in a starred clause"},
	{"an `ensures io` that names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    requires io { io.old ≡ [] }\n    always io { length io.log ≡ 0 }\n    ensures io { x.new ≡ x.old }\n{\n}\n",
		false, nil, ""},
	{"a `canceled` clause that names what a reference becomes",
		"pub async fn keep(x: &mut u8)\n    requires { x.old < 255 }\n    ensures { x.new ≡ x.old }\n    canceled { x.new ≡ x.old }\n{\n}\n",
		false, nil, ""},
	{"a `total_if` that names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    total_if { length x.new ≡ 64 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new keep"}, "names `x.new` in a `total_if` clause"},
	{"a `panics_only_if` that names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    panics_only_if { length x.new ≡ 64 }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, []string{"new keep"}, "names `x.new` in a `panics_only_if` clause"},
	{"the same, speaking of the memory it takes",
		"pub fn keep(x: &mut [u8])\n    requires* { specs.whole x-mir }\n    ensures { x.new ≡ x.old }\n{\n}\n",
		false, nil, ""},
	{"a `spec` whose post-condition names what a reference becomes",
		"pub fn keep(x: &mut [u8])\n    ensures { x.new ≡ x.old }\n    spec { λ run. total_triple (λ _ _ _ _ _. ⊤) (λ _ _. ⊤) (λ _ _ _. x.new ≡ x.old) run }\n{\n}\n",
		false, nil, ""},
	{"a function that may change what a clause cannot see into",
		"pub fn flush(file: &mut File)\n    requires io { length io.old ≡ 0 }\n    ensures io { length io.log ≡ 0 }\n    always io { length io.log ≡ 0 }\n{\n}\n",
		false, nil, ""},
	{"a binder that takes a parameter's name",
		"pub fn count(x: u8) -> u8\n    ensures { result ≡ (λ x. x + 1) x }\n{\n    x + 1\n}\n",
		false, []string{"shadow count"}, "binds `x` again"},
	{"the same, under a name of its own",
		"pub fn count(x: u8) -> u8\n    ensures { result ≡ (λ n. n + 1) x }\n{\n    x + 1\n}\n",
		false, nil, ""},
	{"an `ensures` that equates the result with a cell",
		"pub fn pick(a: &Cell<u8>, b: &Cell<u8>) -> u8\n    ensures { result ≡ a }\n{\n    b.get()\n}\n",
		false, []string{"opaque pick"}, "a clause sees nothing inside a `Cell`"},
	{"the same, of what a reference points to",
		"pub fn pick(a: &u8) -> u8\n    ensures { result ≡ a.now }\n{\n    *a\n}\n",
		false, nil, ""},
	{"a method that overrides a marked default body and carries no mark",
		"pub trait Rate {\n    #[total]\n    fn rate(&self) -> u8\n        ensures { result ≡ 1 }\n    {\n        1\n    }\n}\n\npub struct Cup;\n\nimpl Rate for Cup {\n    fn rate(&self) -> u8 {\n        1\n    }\n}\n",
		false, []string{"override Cup::rate"}, "the trait's does not bind it"},
	{"the same, carrying the mark",
		"pub trait Rate {\n    #[total]\n    fn rate(&self) -> u8\n        ensures { result ≡ 1 }\n    {\n        1\n    }\n}\n\npub struct Cup;\n\nimpl Rate for Cup {\n    #[total]\n    fn rate(&self) -> u8 {\n        1\n    }\n}\n",
		false, nil, ""},
	{"a method that overrides a default body that gives something up",
		"pub trait Rate {\n    #[partial]\n    fn rate(&self) -> u8\n        ensures { result ≡ 1 }\n    {\n        1\n    }\n}\n\npub struct Cup;\n\nimpl Rate for Cup {\n    fn rate(&self) -> u8 {\n        1\n    }\n}\n",
		false, nil, ""},
	{"a pattern with an operator joined to a name",
		"pub fn plus(n: u8) -> bool\n    ensures { elim result [ n+1 ↦ true | _ ↦ false ] }\n{\n    true\n}\n",
		false, []string{"pattern plus"}, "is one name"},
	{"a pattern whose head and nested constructor are matches",
		"pub fn okay(x: Option<Result<u8, u8>>)\n    ensures { elim x [ Some (Ok it) ↦ true | Some (Err _) ↦ false | None ↦ false ] }\n{\n}\n",
		false, nil, ""},
	{"a function that speaks of its IO and not of what else it did",
		"pub fn send(x: u8)\n    requires io { length io.old ≡ 0 }\n    ensures io { length io.log ≡ 1 }\n{\n}\n",
		false, []string{"io send"}, "no `always io`"},
	{"the same, saying it made no other call",
		"pub fn send(x: u8)\n    requires io { length io.old ≡ 0 }\n    ensures io { length io.log ≡ 1 }\n    always io { length io.log ≡ 1 }\n{\n}\n",
		false, nil, ""},
	{"a `main` that promises nothing",
		"fn main() {\n}\n",
		true, []string{"main main", "unconfined main"}, "`main` promises nothing"},
	{"a `main` that says what it returns and nothing of its IO",
		"fn main() -> u8\n    ensures { result ≡ 42 }\n{\n    42\n}\n",
		true, []string{"unconfined main"}, "says nothing of its IO"},
	{"a `main` that is total",
		"#[total]\nfn main() -> u8\n    ensures { result ≡ 42 }\n{\n    42\n}\n",
		true, nil, ""},
	{"a `main` that says what IO it made",
		"fn main() -> u8\n    requires io { length io.old ≡ 0 }\n    always io { length io.log ≡ 0 }\n    ensures { result ≡ 42 }\n{\n    42\n}\n",
		true, nil, ""},
	{"a macro that writes a contract",
		"macro_rules! bounded {\n    (fn $name:ident() -> u8 $body:block) => { fn $name() -> u8 ensures { result < 10 } $body };\n}\n\nbounded!(fn tiny() -> u8 { 1 });\n",
		false, []string{"macro bounded"}, "its 1 call sites are not read here"},
}

// Some fixtures rest on the spec file every one of them has.
func (cc contractCase) files() mem {
	return library(cc.source, whole...)
}

func TestEachRuleIsShownOnce(t *testing.T) {
	var shown []string
	for _, cc := range contracts {
		t.Run(cc.name, func(t *testing.T) {
			m := cc.files()
			if cc.program {
				m = program(cc.source)
			}
			r := audited(t, m, m.paths())
			if len(r.Blocked) > 0 {
				t.Fatalf("blocked: %q", r.Blocked)
			}
			c := the(t, r)
			same(t, raised(c), cc.raises...)
			if cc.says != "" && (len(c.Findings) == 0 || !strings.Contains(c.Findings[0].Msg, cc.says)) {
				t.Fatalf("the first finding does not say %q: %v", cc.says, raisedWith(c))
			}
			for _, f := range c.Findings {
				shown = append(shown, f.Rule)
				if f.File == "" || f.Line == 0 || f.Severity != Warning || f.Crate != "t" {
					t.Fatalf("a finding says where: %+v", f)
				}
			}
			want := 0
			if len(cc.raises) > 0 {
				want = 1
			}
			if got := r.Status(nil); got != want {
				t.Fatalf("status = %d, want %d", got, want)
			}
		})
	}
	// A rule that raises on nothing is a rule nobody has seen work.
	for _, rule := range Rules {
		if rule.Severity == Warning && !slices.Contains(shown, rule.Name) {
			t.Errorf("no contract shows the rule %s", rule.Name)
		}
	}
}

func raisedWith(c *Crate) []string {
	var out []string
	for _, f := range c.Findings {
		out = append(out, f.Rule+" "+f.Function+": "+f.Msg)
	}
	return out
}

// A method of an impl is held to the contract its trait declares and cannot
// weaken it, so the rules read that where the trait declares the method.
func TestAMethodIsReadByWhatItsTraitDeclares(t *testing.T) {
	const pair = `
pub struct Pair { pub left: u8 }

impl Score for Pair {
    fn score(&self) -> u8 {
        self.left
    }
}
`
	for _, cc := range []struct {
		name, trait string
		raises      []string
		owed        []string
	}{
		{"a trait whose method promises nothing",
			"pub trait Score {\n    fn score(&self) -> u8;\n}\n",
			nil, []string{"Score::score"}},
		{"a trait whose method says what it returns",
			"pub trait Score {\n    fn score(&self) -> u8\n        ensures { result ≡ self.left };\n}\n",
			nil, nil},
		{"a trait whose method says less than it seems",
			"pub trait Score {\n    fn score(&self) -> u8\n        ensures { ⊤ };\n}\n",
			[]string{"result Score::score", "trivial Score::score"}, nil},
	} {
		t.Run(cc.name, func(t *testing.T) {
			m := library(cc.trait+pair, whole...)
			r := audited(t, m, m.paths())
			c := the(t, r)
			same(t, raised(c), cc.raises...)
			same(t, owed(c), cc.owed...)
		})
	}

	// What the trait declares is written beside the method that inherits it.
	m := library("pub trait Score {\n    fn score(&self) -> u8\n        ensures { result ≡ self.left };\n}\n"+pair, whole...)
	c := the(t, audited(t, m, m.paths()))
	same(t, listed(c),
		"contract Score::score <- ",
		"contract Pair::score <- ",
		"trait Score <- Score::score",
	)
	for _, it := range c.Items {
		if it.Name == "Pair::score" {
			same(t, strings.Split(it.Text, "\n"),
				"fn score(&self) -> u8",
				"    ensures { result ≡ self.left }  <- Score",
			)
		}
	}
}

// An `ensures` holds only if the function returns. A function that has one
// and nothing that says it returns is a note for the reader, and no rule.
func TestWhatHoldsOnlyIfItReturnsIsANote(t *testing.T) {
	const find = "pub fn find(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n"
	for _, cc := range []struct {
		name, source string
		noted        []string
	}{
		{"nothing says that it returns", find, []string{"ends find"}},
		{"its mark does", "#[total]\n" + find, nil},
		{"the crate's mark does", "#![total]\n" + find, nil},
		{"a clause names when it does", "pub fn find(x: u8) -> u8\n    ensures { result ≡ x }\n    total_if { x < 10 }\n{\n    x\n}\n", nil},
	} {
		t.Run(cc.name, func(t *testing.T) {
			m := library(cc.source, whole...)
			c := the(t, audited(t, m, m.paths()))
			same(t, noted(c), cc.noted...)
			same(t, raised(c))
		})
	}
}

// A note is true of a contract and for a reader to weigh, and no rule holds.
// Each is shown once, and not on a contract that gives it no cause.
var trueOfAContract = []struct {
	name   string
	source string
	noted  []string // `rule function`, in the order read
}{
	{"a `prove!`, which is no promise",
		"#[total]\npub fn kept(x: u8) -> u8\n    prove! { x < 10 }\n    ensures { result ≡ x }\n{\n    x\n}\n",
		[]string{"prove kept"}},
	{"a clause that subtracts",
		"#[total]\npub fn less(x: u8) -> u8\n    ensures { result ≡ x - 1 }\n{\n    x - 1\n}\n",
		[]string{"arith less"}},
	{"one that adds",
		"#[total]\npub fn more(x: u8) -> u8\n    ensures { result ≡ x + 1 }\n{\n    x + 1\n}\n",
		nil},
	{"a `const fn` with a precondition",
		"#[total]\npub const fn below(x: u8) -> u8\n    requires { x < 10 }\n    ensures { result ≡ x }\n{\n    x\n}\n",
		[]string{"const below"}},
	{"a generic function marked total",
		"pub trait Score;\n\n#[total]\npub fn best<T: Score>(x: T) -> T\n    ensures { result ≡ x }\n{\n    x\n}\n",
		[]string{"bounds best"}},
	{"a `spec`, in a crate marked total",
		"#![total]\n\npub fn quiet(x: u8) -> u8\n    ensures { result ≡ x }\n    spec { λ run. true }\n{\n    x\n}\n",
		[]string{"spec quiet"}},
	{"`always io`, on a function that is given a file",
		"pub fn drain(file: &File)\n    always io { length io.log ≡ 0 }\n{\n}\n",
		[]string{"file drain"}},
	{"a method that names its parameters otherwise than its trait",
		"pub trait Cap {\n    fn hold(&self, limit: u8) -> u8\n        ensures { result < limit };\n}\n\npub struct Cup;\n\nimpl Cap for Cup {\n    fn hold(&self, cap: u8) -> u8 {\n        cap\n    }\n}\n",
		[]string{"ends Cap::hold", "renamed Cup::hold"}},
	{"the same, naming them as the trait does",
		"pub trait Cap {\n    fn hold(&self, limit: u8) -> u8\n        ensures { result < limit };\n}\n\npub struct Cup;\n\nimpl Cap for Cup {\n    fn hold(&self, limit: u8) -> u8 {\n        limit\n    }\n}\n",
		[]string{"ends Cap::hold"}},
	{"an `ensures` that says what a reference becomes and never what it was",
		"#[total]\npub fn sort(items: &mut [u8])\n    ensures { sorted items.new }\n{\n}\n",
		[]string{"old sort"}},
	{"the same, saying what it was",
		"#[total]\npub fn insert(items: &mut [u8], x: u8)\n    ensures { sorted items.new × length items.new ≡ length items.old + 1 }\n{\n}\n",
		nil},
}

func TestANoteIsTrueAndNoRuleHolds(t *testing.T) {
	var shown []string
	for _, nc := range trueOfAContract {
		t.Run(nc.name, func(t *testing.T) {
			m := library(nc.source, whole...)
			c := the(t, audited(t, m, m.paths()))
			same(t, noted(c), nc.noted...)
			same(t, raised(c))
			for _, n := range nc.noted {
				shown = append(shown, strings.Fields(n)[0])
			}
		})
	}
	for _, rule := range Rules {
		if rule.Severity == Note && rule.Name != "ends" && rule.Name != "renamed" && !slices.Contains(shown, rule.Name) {
			t.Errorf("no contract shows the note %s", rule.Name)
		}
	}
}
