// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"example.invalid/rex/tools/rx/internal/rattle"
)

// Options says how much of the report is written.
type Options struct {
	Full bool // what each cited definition says, and not only where it stands
}

// A document is the report as one JSON document.
type document struct {
	Status  int      `json:"status"`
	Crates  []crate  `json:"crates"`
	Blocked []string `json:"blocked,omitempty"`
}

type crate struct {
	Dir      string    `json:"dir"`
	Name     string    `json:"name"`
	Program  bool      `json:"program"`
	Surface  []string  `json:"surface"`
	Internal int       `json:"internal"`
	Items    []*Item   `json:"items"`
	External []cite    `json:"external"`
	Findings []verdict `json:"findings"`
	Notes    []verdict `json:"notes"`
	Owed     []*Debt   `json:"owed"`
	Dialect  int       `json:"dialect"`
}

// A cite is a name and what cites it.
type cite struct {
	Name string `json:"name"`
	By   string `json:"by"`
}

// A verdict is a finding, with what the allow-list says of it.
type verdict struct {
	Finding
	Allowed bool   `json:"allowed"`
	Reason  string `json:"reason,omitempty"`
}

// JSON is the report as one JSON document. An allowance's reason is written
// beside the finding it covers.
func (r *Report) JSON(allow []Allowance) ([]byte, error) {
	d := document{Status: r.Status(allow), Blocked: r.Blocked, Crates: []crate{}}
	for _, c := range r.Crates {
		d.Crates = append(d.Crates, crate{
			Dir: c.Dir, Name: c.Name, Program: c.Program(),
			Surface: pathsOf(c), Internal: c.Internal, Items: c.Items,
			External: cited(c.External), Findings: judged(c.Findings, allow), Notes: judged(c.Notes, allow),
			Owed: c.Owed, Dialect: c.Dialect,
		})
	}
	return json.MarshalIndent(d, "", "  ")
}

func pathsOf(c *Crate) []string {
	var out []string
	for _, fn := range c.Surface {
		out = append(out, fn.Path)
	}
	return out
}

func cited(external map[string]string) []cite {
	names := make([]string, 0, len(external))
	for name := range external {
		names = append(names, name)
	}
	sort.Strings(names)
	out := []cite{}
	for _, name := range names {
		out = append(out, cite{Name: name, By: external[name]})
	}
	return out
}

func judged(findings []*Finding, allow []Allowance) []verdict {
	out := []verdict{}
	for _, f := range findings {
		out = append(out, verdict{Finding: *f, Allowed: f.Allowed(allow), Reason: f.Reason(allow)})
	}
	return out
}

// Text is the report as a person reads it: for each crate that has something
// to say, what to read and where it stands, what says less than it seems to,
// what is true of it and for a reader to weigh, and what it owes; then an
// allowance that covers nothing, and what could not be read.
func (r *Report) Text(o Options, allow []Allowance) string {
	var b strings.Builder
	contracts, items, warnings, notes, owed, libraries := 0, 0, 0, 0, 0, 0
	for _, c := range r.Crates {
		contracts += len(c.publicContracts())
		items += len(c.Items)
		warnings += len(c.Findings)
		notes += len(c.Notes)
		owed += len(c.Owed)
		if !c.Program() {
			libraries++
		}
	}
	fmt.Fprintf(&b, "rx audit: %s, %s, %s; %s, %s; %s\n",
		counted(len(r.Crates), "crate", "crates"), counted(contracts, "public contract", "public contracts"), counted(items, "thing to read", "things to read"),
		counted(warnings, "warning", "warnings"), counted(notes, "note", "notes"), counted(owed, "contract owed", "contracts owed"))
	if libraries > 0 {
		what := fmt.Sprintf("%d of the %s are libraries", libraries, counted(len(r.Crates), "crate", "crates"))
		if libraries == 1 {
			what = fmt.Sprintf("1 of the %s is a library", counted(len(r.Crates), "crate", "crates"))
		}
		fmt.Fprintf(&b, "%s: a library's contracts hold as stated only from a verified program (Rattle's threat model)\n", what)
	}
	if len(allow) > 0 {
		fmt.Fprintf(&b, "%s allows %s\n", allowList, counted(len(allow), "finding", "findings"))
	}
	for _, c := range r.Crates {
		c.text(&b, o, allow)
	}
	if stale := Unused(allow, r.Crates); len(stale) > 0 {
		fmt.Fprintf(&b, "\nALLOWED FOR NOTHING  a reason on file for a weakness that is gone\n")
		for _, a := range stale {
			fmt.Fprintf(&b, "  %s  %s in %s: %s\n", a.Rule, a.Function, a.Crate, a.Reason)
		}
	}
	if len(r.Blocked) > 0 {
		fmt.Fprintf(&b, "\nBLOCKED  the audit could not read these, so nothing here passes (exit 3)\n")
		for _, line := range r.Blocked {
			fmt.Fprintf(&b, "  %s\n", line)
		}
	}
	return b.String()
}

// publicContracts is the public contracts: the functions of the surface that
// a contract is read by.
func (c *Crate) publicContracts() []*rattle.Fn {
	var out []*rattle.Fn
	for _, fn := range c.Surface {
		if c.contracted(fn) {
			out = append(out, fn)
		}
	}
	return out
}

// allowList is where an allowance is written, as the report names it.
const allowList = "tools/policy/contracts.toml"

// counted is a number with its noun: `1 crate` or `3 crates`.
func counted(n int, one, many string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", one)
	}
	return fmt.Sprintf("%d %s", n, many)
}

func (c *Crate) text(b *strings.Builder, o Options, allow []Allowance) {
	// A crate with nothing to read, nothing owed and nothing wrong in it is
	// counted in the first line and not written out.
	if len(c.Items) == 0 && len(c.Findings) == 0 && len(c.Notes) == 0 && len(c.Owed) == 0 && c.Dialect == 0 {
		return
	}
	contracts := len(c.publicContracts())
	fmt.Fprintf(b, "\n%s  %s", c.Dir, c.Name)
	if c.Program() {
		fmt.Fprint(b, ", a program: its verdict is about `main`")
	} else {
		fmt.Fprint(b, ", a library: its surface is what its public items promise")
	}
	fmt.Fprintf(b, "; %s, %s", counted(contracts, "public contract", "public contracts"), counted(len(c.Owed), "contract owed", "contracts owed"))
	if c.Dialect > 0 {
		fmt.Fprintf(b, " and %d in the dialect (`.rs`), where Rattle takes none yet", c.Dialect)
	}
	if c.Internal > 0 {
		fmt.Fprintf(b, "; %d internal", c.Internal)
	}
	fmt.Fprintln(b)

	// A contract's text is what is read; what it cites is found by its place,
	// and read in full when asked.
	if len(c.Items) > 0 || len(c.External) > 0 {
		fmt.Fprintln(b, "  READ")
	}
	for _, it := range c.Items {
		fmt.Fprintf(b, "    %-9s %-40s %s", it.Kind, it.Name, where(it))
		if it.By != "" {
			fmt.Fprintf(b, "  <- %s", it.By)
		}
		fmt.Fprintln(b)
		if it.Text != "" && (o.Full || it.Kind == "contract") {
			for _, l := range strings.Split(it.Text, "\n") {
				fmt.Fprintf(b, "        | %s\n", l)
			}
		}
	}
	for _, name := range sortedKeys(c.External) {
		fmt.Fprintf(b, "    %-9s %-40s %s  <- %s\n", "library", name, "Rattle's own; the pin covers it", c.External[name])
	}
	if len(c.Findings) > 0 {
		fmt.Fprintln(b, "  FINDINGS")
		for _, f := range c.Findings {
			fmt.Fprintf(b, "    %-9s %-40s %s:%d\n", f.Rule, f.Function, f.File, f.Line)
			fmt.Fprintf(b, "      %s\n", f.Msg)
			if reason := f.Reason(allow); reason != "" {
				fmt.Fprintf(b, "      allowed: %s\n", reason)
			} else {
				fmt.Fprintf(b, "      %s\n", holds(f.Rule))
			}
		}
	}
	if len(c.Notes) > 0 {
		fmt.Fprintln(b, "  NOTES")
		for _, f := range c.Notes {
			fmt.Fprintf(b, "    %-9s %-40s %s:%d\n", f.Rule, f.Function, f.File, f.Line)
			fmt.Fprintf(b, "      %s\n", f.Msg)
		}
	}
	if len(c.Owed) > 0 {
		fmt.Fprintf(b, "  OWED  public functions that return or change something and promise nothing (RFC 0005)\n")
		for _, d := range c.Owed {
			fmt.Fprintf(b, "    %-9s %-40s %s:%d  %s\n", "owed", d.Path, d.File, d.Line, d.Why)
		}
	}
}

// where is an item's place, as an editor opens it.
func where(it *Item) string {
	at := it.File
	if it.Line > 0 {
		at = fmt.Sprintf("%s:%d", it.File, it.Line)
	}
	return at
}

func sortedKeys(m map[string]string) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// holds is what the rule asks of a contract, beside a finding no allowance
// covers: the shape of what to write instead.
func holds(rule string) string {
	if r := RuleOf(rule); r != nil {
		return "holds when: " + lower(r.Holds) + from(r.From)
	}
	return ""
}

func from(where string) string {
	if where == "" {
		return ""
	}
	return " (" + where + ")"
}

func lower(s string) string {
	if s == "" {
		return s
	}
	return strings.ToLower(s[:1]) + s[1:]
}
