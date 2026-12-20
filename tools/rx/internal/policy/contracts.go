// SPDX-License-Identifier: Apache-2.0 OR MIT

package policy

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"example.invalid/rex/tools/rx/internal/audit"
)

// contractsFile is the allow-list of the contract checks: each entry is one
// public contract that says less than it seems to, kept for a reason that is
// written there. It is the only way one stays out of the gate's red.
const contractsFile = "tools/policy/contracts.toml"

// ContractLayers is where a contract of ours can be written: the three layers
// of RFC 0001. `tools/smoke/` is Rattle's own, and not ours to read.
var ContractLayers = []string{"kernel", "user", "host"}

// Audit reads the crates under each of under, for their contracts: each `.rt`
// file, where alone Rattle takes one, with the `.rs` beside it, the build file
// that names the crate, and the specs and proofs its clauses cite
// (internal/audit). The allow-list is read with them. The three layers are
// read once for every check that reads them.
func Audit(t *Tree, under []string) (*audit.Report, []audit.Allowance, error) {
	if slices.Equal(under, ContractLayers) && t.audit != nil {
		return t.audit, t.allow, nil
	}
	var paths []string
	for _, layer := range under {
		for _, p := range t.Under(layer) {
			if ext := path.Ext(p); ext == ".rt" || ext == ".rs" || ext == ".antt" || strings.HasSuffix(p, "/BUILD.bazel") {
				paths = append(paths, p)
			}
		}
	}
	r, err := audit.Read(treeReader{t}, paths)
	if err != nil {
		return nil, nil, err
	}
	r.Audit()
	allow, err := Allowances(t)
	if err != nil {
		return nil, nil, err
	}
	if slices.Equal(under, ContractLayers) {
		t.audit, t.allow = r, allow
	}
	return r, allow, nil
}

// Allowances is what tools/policy/contracts.toml allows. A tree with no
// allow-list allows nothing; one whose allow-list cannot be read is an error,
// since what it allows is then unknown.
func Allowances(t *Tree) ([]audit.Allowance, error) {
	if !t.Has(contractsFile) {
		return nil, nil
	}
	src, err := t.Read(contractsFile)
	if err != nil {
		return nil, err
	}
	allow, err := audit.LoadAllowances(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", contractsFile, err)
	}
	return allow, nil
}

// treeReader is the tree as the audit reads it.
type treeReader struct{ t *Tree }

func (r treeReader) Read(p string) ([]byte, error) { return r.t.Read(p) }

// contractCheck is the check for one rule of the audit: every public contract
// of the three layers that says less than it seems to in that rule's way and
// that no allowance covers. What the audit could not read is said in every
// one of them, since each is a test of its own: a contract nobody could read
// has passed nothing (AGENTS.md, rule 13).
func contractCheck(rule string) func(*Tree) ([]Finding, error) {
	return func(t *Tree) ([]Finding, error) {
		r, allow, err := Audit(t, ContractLayers)
		if err != nil {
			return nil, err
		}
		name := "contract-" + rule
		var out []Finding
		for _, b := range r.Blocked {
			out = append(out, Finding{Rule: name, Msg: "the contracts could not be read, so none of them passes: " + b})
		}
		for _, c := range r.Crates {
			for _, f := range c.Findings {
				if f.Rule == rule && !f.Allowed(allow) {
					out = append(out, Finding{Path: f.File, Line: f.Line, Rule: name, Msg: fmt.Sprintf("%s: %s", f.Function, f.Msg)})
				}
			}
		}
		for _, a := range audit.Unused(allow, r.Crates) {
			if a.Rule == rule {
				out = append(out, Finding{Path: contractsFile, Rule: name, Msg: fmt.Sprintf("the allowance for %s in %s covers no finding: the contract was strengthened or is gone, and the reason on file is no longer the truth", a.Function, a.Crate)})
			}
		}
		return out, nil
	}
}
