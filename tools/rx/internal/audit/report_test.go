// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"encoding/json"
	"strings"
	"testing"
)

// The report is what a person reads: each crate's contracts with their text,
// what they rest on, what misleads and what is true of them, what is owed,
// and — when something could not be read — that, and nothing passing.
func TestTheReportIsWrittenToBeRead(t *testing.T) {
	m := wired()
	r := audited(t, m, m.paths())
	text := r.Text(Options{}, nil)
	for _, want := range []string{
		"rx audit: 1 crate, 1 public contract, 11 things to read; 0 warnings, 0 notes; 1 contract owed",
		"1 of the 1 crate is a library: a library's contracts hold as stated only from a verified program",
		"\nt  rx_t, a library: its surface is what its public items promise; 1 public contract, 1 contract owed; 1 internal",
		"  READ\n    contract  load                                     t/src/lib.rt:13",
		"        | pub fn load(module: &[u8]) -> Record",
		"        |     requires { length module.now ≤ types.LIMIT }",
		"definition decode                                   t/specs/Lib.antt:5  <- load",
		"Rattle.core.specs.Unsafe.Memory.bytes_at",
		"Rattle's own; the pin covers it",
		"  OWED  public functions that return or change something and promise nothing (RFC 0005)",
		"bare                                     t/src/lib.rt:28  returns a value and promises nothing",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("the report does not say %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "abbrev pub decode") {
		t.Error("a definition's text is written only when asked for in full")
	}
	if full := r.Text(Options{Full: true}, nil); !strings.Contains(full, "abbrev pub decode : ℕ → ℕ") {
		t.Errorf("-full does not write what a definition says:\n%s", full)
	}
	if strings.Contains(text, "BLOCKED") {
		t.Error("nothing was blocked, and the report says so was")
	}

	// A finding shows the reason of the allowance that covers it, or what the
	// rule asks instead.
	m = library("pub fn pick(x: u8) -> u8\n    requires { x < 10 }\n{\n    x\n}\n")
	allow, err := LoadAllowances([]byte("[[allow]]\nrule = \"result\"\ncrate = \"t\"\nfunction = \"pick\"\nreason = \"The caller bounds it.\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	c := the(t, audited(t, m, m.paths()))
	if text := (&Report{Crates: []*Crate{c}}).Text(Options{}, allow); !strings.Contains(text, "allowed: The caller bounds it.") {
		t.Errorf("the allowance's reason is not beside the finding:\n%s", text)
	}
	if text := (&Report{Crates: []*Crate{c}}).Text(Options{}, nil); !strings.Contains(text, "holds when: a function that returns a value has an `ensures` that says what the value is") {
		t.Errorf("what the rule asks is not beside the finding:\n%s", text)
	}

	// One JSON document, with the same in it.
	data, err := r.JSON(nil)
	if err != nil {
		t.Fatal(err)
	}
	var d struct {
		Status int
		Crates []struct {
			Name     string
			Surface  []string
			Items    []Item
			External []struct{ Name, By string }
			Owed     []*Debt
		}
		Blocked []string
	}
	if err := json.Unmarshal(data, &d); err != nil {
		t.Fatal(err)
	}
	if d.Status != 0 || len(d.Crates) != 1 || d.Crates[0].Name != "rx_t" || len(d.Crates[0].Items) != 11 || d.Crates[0].External[0].Name != "Prim.Native.Nat.ℕ" || len(d.Crates[0].Owed) != 1 {
		t.Fatalf("the document is not the report: %s", data[:min(len(data), 400)])
	}
}
