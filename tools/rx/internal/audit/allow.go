// SPDX-License-Identifier: Apache-2.0 OR MIT

package audit

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

// An Allowance is one finding a contract is allowed to keep, with the reason.
// It is the only way a contract that says less than it seems to stays out of
// the gate's red: the reason is written where the check reads it, and where a
// person who wants to disagree finds it (AGENTS.md, rule 3 says the same of a
// verdict's escapes).
type Allowance struct {
	Rule     string `toml:"rule"`
	Crate    string `toml:"crate"`
	Function string `toml:"function"`
	Reason   string `toml:"reason"`
}

// LoadAllowances reads the allow-list. An entry is refused that names no rule,
// or that gives no reason: an allowance without a reason is an escape.
func LoadAllowances(data []byte) ([]Allowance, error) {
	var file struct {
		Allow []Allowance `toml:"allow"`
	}
	if err := toml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	for _, a := range file.Allow {
		switch {
		case RuleOf(a.Rule) == nil:
			return nil, fmt.Errorf("rule = %q: the rules are %s", a.Rule, ruleNames())
		case RuleOf(a.Rule).Severity != Warning:
			return nil, fmt.Errorf("rule = %q: a note is held by nobody, so there is nothing to allow", a.Rule)
		case a.Crate == "" || a.Function == "":
			return nil, fmt.Errorf("rule = %q: an allowance names its crate and its function", a.Rule)
		case a.Reason == "":
			return nil, fmt.Errorf("%s %s %s: an allowance says why", a.Crate, a.Rule, a.Function)
		}
	}
	return file.Allow, nil
}

// Allowed says whether an allowance covers the finding.
func (f *Finding) Allowed(allow []Allowance) bool {
	for _, a := range allow {
		if a.Rule == f.Rule && a.Crate == f.Crate && a.Function == f.Function {
			return true
		}
	}
	return false
}

// Reason is what the allowance covering the finding says, or "".
func (f *Finding) Reason(allow []Allowance) string {
	for _, a := range allow {
		if a.Rule == f.Rule && a.Crate == f.Crate && a.Function == f.Function {
			return a.Reason
		}
	}
	return ""
}

// Unused returns the allowances that cover no finding of a crate that was
// read. One is a contract that was strengthened and its allowance left
// behind: a reason on file for a weakness that is gone, which the next reader
// would take for the truth. An allowance for a crate that was not read is
// not judged: `rx audit` reads what it was asked for.
func Unused(allow []Allowance, crates []*Crate) []Allowance {
	var out []Allowance
	for _, a := range allow {
		var read *Crate
		for _, c := range crates {
			if c.Dir == a.Crate {
				read = c
			}
		}
		if read == nil {
			continue
		}
		used := false
		for _, f := range read.Findings {
			used = used || a.Rule == f.Rule && a.Function == f.Function
		}
		if !used {
			out = append(out, a)
		}
	}
	return out
}
