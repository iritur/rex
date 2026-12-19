// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// Claim is one entry of the claims registry: `claims/NNNN-name.toml`.
type Claim struct {
	Path      string // "claims/0001-ring-submit-latency.toml"
	Number    string // "0001"
	Name      string // the `name` key; must equal the file name's name part
	Status    string // "pending", "tracked" or "gating"
	Milestone string
	Statement string
	Baseline  struct{ System, Path, Notes string }
	Owner     struct{ Document, Section, Notes string }
	Workload  struct {
		Path          string
		Repeat, Batch int
		Notes         string
	}
	Metrics struct {
		Primary   string
		Secondary []string
	}
	Threshold map[string]map[string]float64 // e.g. {"ns_per_op_p99": {"max": 50}}
	// RelativeTo holds a bound whose value is another metric and not a
	// number. claims/0013 writes `{ max_multiple_of = "ns_uncontended_read",
	// value = 2 }`: the `value` is in Threshold, and the metric is here, as
	// {"ns_hard_read_wait_ordered_p99": {"max_multiple_of": "ns_uncontended_read"}}.
	RelativeTo map[string]map[string]string
	Hardware   struct{ Runner, Notes string }
	Reproduce  struct{ Command string }
	Diagnosis  map[string]string
}

// statuses is what `status` may be, per claims/README.md rule 2: `gating`
// fails the build on a regression, and `tracked` only records.
var statuses = []string{"pending", "tracked", "gating"}

// claimText is a Claim read with every threshold bound left as it was
// written, since a bound can name another metric rather than a number.
type claimText struct {
	Claim
	Threshold map[string]map[string]any
}

// ParseClaim reads one registry entry. It is an error for the file's `name`
// to differ from its file name's, or for a malformed file name.
func ParseClaim(path string, src []byte) (Claim, error) {
	number, name, ok := splitName(path, ".toml")
	if !ok {
		return Claim{}, fmt.Errorf("%s: file name is not NNNN-name.toml", path)
	}
	var file claimText
	if _, err := toml.Decode(string(src), &file); err != nil {
		return Claim{}, fmt.Errorf("%s: %w", path, err)
	}
	c, err := file.sortThresholds()
	if err != nil {
		return Claim{}, fmt.Errorf("%s: %w", path, err)
	}
	c.Path, c.Number = path, number
	switch {
	case c.Name == "":
		return Claim{}, fmt.Errorf("%s: states no name", path)
	case c.Name != name:
		return Claim{}, fmt.Errorf("%s: states name %q, and its file name says %q", path, c.Name, name)
	}
	return c, nil
}

// sortThresholds files each threshold bound by what it holds: a number is a
// bound, and the name of a metric is what a bound is relative to. Both come
// from the table as it was written and from nothing else.
func (file claimText) sortThresholds() (Claim, error) {
	c := file.Claim
	c.Threshold = nil
	var relative map[string]map[string]string
	for metric, bounds := range file.Threshold {
		for bound, value := range bounds {
			switch v := value.(type) {
			case int64:
				setBound(&c.Threshold, metric, bound, float64(v))
			case float64:
				setBound(&c.Threshold, metric, bound, v)
			case string:
				if relative == nil {
					relative = map[string]map[string]string{}
				}
				if relative[metric] == nil {
					relative[metric] = map[string]string{}
				}
				relative[metric][bound] = v
			default:
				return Claim{}, fmt.Errorf("threshold %s.%s is a %T, not a number or the name of a metric", metric, bound, value)
			}
		}
	}
	c.RelativeTo = relative
	return c, nil
}

func setBound(threshold *map[string]map[string]float64, metric, bound string, value float64) {
	if *threshold == nil {
		*threshold = map[string]map[string]float64{}
	}
	if (*threshold)[metric] == nil {
		(*threshold)[metric] = map[string]float64{}
	}
	(*threshold)[metric][bound] = value
}

// Problems returns each way a claim is not sound as a registry entry, as
// short sentences: a status outside the three; an empty name, statement,
// reproduce command or primary metric; an owner document that is empty or
// that `exists` says is missing; a baseline path that is set and missing; a
// reproduce command that does not start with "rx " or whose first word after
// it `known` says is not a command.
//
// A nil exists or known is not asked: nothing is reported missing or unknown
// by a checker that was not given one.
func Problems(c Claim, exists func(path string) bool, known func(command string) bool) []string {
	var out []string
	if !slices.Contains(statuses, c.Status) {
		out = append(out, fmt.Sprintf("status %q is not pending, tracked or gating", c.Status))
	}
	for _, field := range []struct{ name, value string }{
		{"name", c.Name},
		{"statement", c.Statement},
		{"reproduce command", c.Reproduce.Command},
		{"primary metric", c.Metrics.Primary},
	} {
		if strings.TrimSpace(field.value) == "" {
			out = append(out, field.name+" is empty")
		}
	}
	switch doc := c.Owner.Document; {
	case doc == "":
		out = append(out, "owner document is empty")
	case exists != nil && !exists(doc):
		out = append(out, fmt.Sprintf("owner document %s is missing", doc))
	}
	if path := c.Baseline.Path; path != "" && exists != nil && !exists(path) {
		out = append(out, fmt.Sprintf("baseline path %s is missing", path))
	}
	if cmd := c.Reproduce.Command; strings.TrimSpace(cmd) != "" {
		rest, ok := strings.CutPrefix(cmd, "rx ")
		word := strings.Fields(rest)
		switch {
		case !ok:
			out = append(out, fmt.Sprintf("reproduce command %q does not start with \"rx \"", cmd))
		case len(word) == 0:
			out = append(out, fmt.Sprintf("reproduce command %q names no command after \"rx\"", cmd))
		case known != nil && !known(word[0]):
			out = append(out, fmt.Sprintf("reproduce command %q names %q, which is not a command", cmd, word[0]))
		}
	}
	return out
}

// snapshotClaim is one row of the snapshot. The keys are written in the
// order they are declared.
type snapshotClaim struct {
	Number    string                        `json:"number"`
	Name      string                        `json:"name"`
	Status    string                        `json:"status"`
	Milestone string                        `json:"milestone"`
	Primary   string                        `json:"primary"`
	Threshold map[string]map[string]float64 `json:"threshold"`
}

// Snapshot is the registry as one deterministic JSON document: an object
// with one key "claims", an array sorted by number of objects with keys
// number, name, status, milestone, primary, threshold. Two bytes per indent,
// no HTML escaping, a trailing newline.
func Snapshot(claims []Claim) ([]byte, error) {
	rows := make([]snapshotClaim, 0, len(claims))
	for _, c := range claims {
		threshold := c.Threshold
		if threshold == nil {
			// An absent table is an empty one; `null` would be a third state.
			threshold = map[string]map[string]float64{}
		}
		rows = append(rows, snapshotClaim{
			Number:    c.Number,
			Name:      c.Name,
			Status:    c.Status,
			Milestone: c.Milestone,
			Primary:   c.Metrics.Primary,
			Threshold: threshold,
		})
	}
	slices.SortStableFunc(rows, func(a, b snapshotClaim) int {
		return strings.Compare(a.Number, b.Number)
	})
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(struct {
		Claims []snapshotClaim `json:"claims"`
	}{rows}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
