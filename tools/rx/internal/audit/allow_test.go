// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"strings"
	"testing"
)

// An allowance is the one way a contract that says less than it seems to
// stays out of the gate's red, and it says why, for one contract.
func TestAnAllowanceSaysWhyAndCoversOneContract(t *testing.T) {
	m := library("pub fn pick(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n")
	r := audited(t, m, m.paths())
	if r.Status(nil) != 1 {
		t.Fatalf("status = %d, want 1: the contract misleads", r.Status(nil))
	}
	const list = "# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n[[allow]]\nrule = \"result\"\ncrate = \"t\"\nfunction = \"pick\"\nreason = \"The value is the caller's to check: the frame reads it once and bounds it there.\"\n"
	allow, err := LoadAllowances([]byte(list))
	if err != nil || len(allow) != 1 {
		t.Fatalf("the allow-list is read as %v, %v", allow, err)
	}
	if got := r.Status(allow); got != 0 {
		t.Fatalf("status = %d with the allowance, want 0", got)
	}
	f := the(t, r).Findings[0]
	if !f.Allowed(allow) || !strings.HasPrefix(f.Reason(allow), "The value is the caller's to check") {
		t.Fatalf("the finding does not show the reason: %q", f.Reason(allow))
	}
	if len(Unused(allow, r.Crates)) != 0 {
		t.Fatal("the allowance covers a finding, so it is not unused")
	}

	// Another function's finding is not covered, whatever it says.
	m = library("pub fn pick(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n\npub fn choose(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n")
	r = audited(t, m, m.paths())
	if got := r.Status(allow); got != 1 {
		t.Fatalf("status = %d: `choose` is not `pick`, and the allowance says nothing of it", got)
	}

	// A contract that was strengthened leaves its allowance behind: a reason
	// on file for a weakness that is gone.
	m = library("pub fn pick(x: u8) -> u8\n    ensures { result ≡ x }\n{\n    x\n}\n")
	r = audited(t, m, m.paths())
	stale := Unused(allow, r.Crates)
	if len(stale) != 1 || stale[0].Function != "pick" || stale[0].Crate != "t" {
		t.Fatalf("the stale allowances are %+v, want the one for `pick`", stale)
	}
	// An allowance for a crate that was not read is not judged.
	if len(Unused(allow, nil)) != 0 {
		t.Fatalf("nothing was read, and %+v was judged", Unused(allow, nil))
	}
}

// An allowance is refused that names no rule, a note, no contract or no
// reason: one without a reason is an escape (AGENTS.md, rule 3).
func TestAnAllowanceIsRefusedThatWouldBeAnEscape(t *testing.T) {
	for _, cc := range []struct{ entry, says string }{
		{"rule = \"nosuch\"", "the rules are"},
		{"rule = \"ends\"", "a note is held by nobody"},
		{"rule = \"result\"", "names its crate and its function"},
		{"rule = \"result\"\ncrate = \"t\"\nfunction = \"pick\"\nreason = \"\"", "an allowance says why"},
	} {
		if allow, err := LoadAllowances([]byte("[[allow]]\n" + cc.entry + "\n")); err == nil || !strings.Contains(err.Error(), cc.says) {
			t.Errorf("%q is read as %v, %v; want a refusal saying %q", cc.entry, allow, err, cc.says)
		}
	}
}
