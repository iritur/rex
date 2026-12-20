// SPDX-License-Identifier: Apache-2.0 OR MIT

package policy

import (
	"fmt"
	"strings"
	"testing"
)

// ward is the Rattle file of a crate of the frame, where a contract of ours
// can be written: the licence, a blank line, and what a mutation puts below.
const ward = "kernel/ring/src/ward.rt"

// inWard is a contract written at the third line of `ward`, where a mutation
// puts the function the contract checks read.
func inWard(contract string) string { return licence + contract }

// allowList is the allow-list's own first line, which is a TOML comment.
const allowList = "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n"

// contractMutations is one public contract per contract check, each saying
// less than it seems to in the way that check is written for. The shapes are
// the ones internal/audit shows raising once; a check is a test of its own,
// so each has to be shown red here too.
func contractMutations() []mutation {
	warded := func(contract string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) {
			ringCrate(t, dir)
			put(t, dir, ward, inWard(contract))
		}
	}
	all := []mutation{
		{"contract-result", ward, 3, "returns a value, and no `ensures` says what it is", warded("pub fn pick(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n"), false},
		{"contract-mut", ward, 3, "no `ensures` says what it becomes", warded("pub fn bump(x: &mut u8)\n    requires { *x < 255 }\n{\n}\n"), false},
		{"contract-new", ward, 4, "speaks of `x.new`", warded("pub fn poke(x: &mut u8)\n    requires { x.new > 0 }\n    ensures { x.new ≡ x.old }\n{\n}\n"), false},
		{"contract-starred", ward, 4, "in a starred clause", warded("pub fn keep(x: &mut [u8])\n    requires* { length x.new ≡ 64 }\n    ensures { x.new ≡ x.old }\n{\n}\n"), false},
		{"contract-trivial", ward, 4, "holds of everything", warded("pub fn pass(x: u8) -> u8\n    ensures { ⊤ }\n{\n    x\n}\n"), false},
		{"contract-pattern", ward, 6, "binds a new variable", warded("pub const LIMIT: u8 = 7;\n\npub fn holds(x: Option<u8>) -> bool\n    ensures { elim result [ Some LIMIT ↦ true | None ↦ false ] }\n{\n    true\n}\n"), false},
		{"contract-shadow", ward, 4, "binds `x` again", warded("pub fn count(x: u8) -> u8\n    ensures { result ≡ (λ x. x + 1) x }\n{\n    x + 1\n}\n"), false},
		{"contract-opaque", ward, 4, "sees nothing inside a `Cell`", warded("pub fn pick(a: &Cell<u8>) -> u8\n    ensures { result ≡ a }\n{\n    a.get()\n}\n"), false},
		{"contract-override", ward, 15, "the trait's does not bind it", warded("pub trait Rate {\n    #[total]\n    fn rate(&self) -> u8\n        ensures { result ≡ 1 }\n    {\n        1\n    }\n}\n\npub struct Cup;\n\nimpl Rate for Cup {\n    fn rate(&self) -> u8 {\n        1\n    }\n}\n"), false},
		{"contract-io", ward, 3, "has no `always io`", warded("pub fn send(x: u8)\n    requires io { length io.old ≡ 0 }\n    ensures io { length io.log ≡ 1 }\n{\n}\n"), false},
		{"contract-macro", ward, 3, "call sites are not read here", warded("macro_rules! bounded {\n    (fn $name:ident() -> u8 $body:block) => { fn $name() -> u8 ensures { result < 10 } $body };\n}\n\nbounded!(fn tiny() -> u8 { 1 });\n"), false},
	}
	// A program's verdict is about `main`, so the two checks on it need a program.
	program := func(contract string) func(t *testing.T, dir string) {
		return func(t *testing.T, dir string) {
			put(t, dir, "host/tool/src/main.rt", licence+contract)
		}
	}
	all = append(all,
		mutation{"contract-main", "host/tool/src/main.rt", 3, "`main` promises nothing", program("fn main() {\n}\n"), false},
		mutation{"contract-unconfined", "host/tool/src/main.rt", 3, "says nothing of its IO", program("fn main() -> u8\n    ensures { result ≡ 42 }\n{\n    42\n}\n"), false},
	)
	// What cannot be read is said by every check, since each is a test of its own.
	all = append(all, mutation{"contract-result", "", 0, "could not be read", warded("pub fn open(x: u8) -> u8\n    requires { x < 10\n{\n    x\n}\n"), false})
	// An allowance that covers no finding is a reason on file for a weakness that is gone.
	all = append(all, mutation{"contract-result", contractsFile, 0, "covers no finding", func(t *testing.T, dir string) {
		ringCrate(t, dir)
		put(t, dir, ward, inWard("pub fn pick(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n"))
		put(t, dir, contractsFile, allowanceFor("result", "ward::pick"))
	}, false})
	return all
}

// ringCrate is a crate of the frame in the shape abi has: the dialect's root,
// which declares beside it a file of Rattle's own, where its functions are
// contracted.
func ringCrate(t *testing.T, dir string) {
	put(t, dir, "kernel/ring/src/lib.rs", licence+"//! The ring.\n\npub mod ward;\n")
}

// allowanceFor is an allow-list with one entry, for a rule and a function of the ward.
func allowanceFor(rule, function string) string {
	return allowList + fmt.Sprintf("[[allow]]\nrule = %q\ncrate = \"kernel/ring\"\nfunction = %q\nreason = \"The caller bounds it.\"\n", rule, function)
}

// An allowance keeps a finding out of the red, for that contract alone; and a
// file in the dialect is not read for contracts, since Rattle takes none there.
func TestAnAllowanceCoversOneContractAndTheDialectIsNotRead(t *testing.T) {
	weak := "pub fn pick(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n"
	quiet := []struct {
		name   string
		change func(t *testing.T, dir string)
	}{
		{"an allowance with its reason", func(t *testing.T, dir string) {
			ringCrate(t, dir)
			put(t, dir, ward, inWard(weak))
			put(t, dir, contractsFile, allowanceFor("result", "ward::pick"))
		}},
		{"a contract that says what the value is", func(t *testing.T, dir string) {
			ringCrate(t, dir)
			put(t, dir, ward, inWard("pub fn pick(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n"))
		}},
		{"a public function of a `.rs` file, where Rattle takes no contract (RFC 0005)", func(t *testing.T, dir string) {
			put(t, dir, "kernel/ring/src/lib.rs", licence+"pub fn pick(x: u8) -> u8 {\n    x\n}\n")
		}},
		{"Rattle's own smoke crate, which is not ours to read", func(t *testing.T, dir string) {
			put(t, dir, "tools/smoke/a/src/ward.rt", rattlesOwn+weak)
		}},
	}
	for _, q := range quiet {
		t.Run(q.name, func(t *testing.T) {
			dir := green(t)
			q.change(t, dir)
			for _, rule := range warningRules() {
				for _, f := range run(t, open(t, dir), "contract-"+rule) {
					t.Errorf("lint-contract-%s fired where the rule does not reach: %s", rule, f)
				}
			}
		})
	}

	// The allowance covers `pick` and no other function.
	dir := green(t)
	ringCrate(t, dir)
	put(t, dir, ward, inWard(weak+"\npub fn choose(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n"))
	put(t, dir, contractsFile, allowanceFor("result", "ward::pick"))
	if found := run(t, open(t, dir), "contract-result"); len(found) != 1 || !strings.Contains(found[0].Msg, "choose") {
		t.Fatalf("lint-contract-result said %v, want one finding on `choose` alone", found)
	}

	// An allow-list that names no rule is an error and never an empty pass.
	dir = green(t)
	put(t, dir, contractsFile, allowList+"[[allow]]\nrule = \"nosuch\"\ncrate = \"kernel/ring\"\nfunction = \"pick\"\nreason = \"none\"\n")
	if c, _ := Find("contract-result"); c.Run != nil {
		if _, err := c.Run(open(t, dir)); err == nil {
			t.Error("lint-contract-result passed on an allow-list it cannot read")
		}
	}
}

// warningRules is the name of every check the audit holds, as `rx lint`
// writes it without `lint-contract-`.
func warningRules() []string {
	var out []string
	for _, c := range Registry() {
		if strings.HasPrefix(c.Name, "lint-contract-") {
			out = append(out, strings.TrimPrefix(c.Name, "lint-contract-"))
		}
	}
	return out
}
