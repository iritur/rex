// SPDX-License-Identifier: Apache-2.0 OR MIT

package policy

import (
	"bytes"
	"fmt"
	"os"
	"path"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"example.invalid/rex/tools/rx/internal/registries"
)

// Where the registries are. A citation in prose may write `claims/0009` for
// `records/claims/0009-…`, so a path that names a claim is resolved through
// claimPath and never compared as it is written.
const (
	rfcDir    = "docs/rfc"
	claimsDir = "records/claims"
	intentDir = "records/intent"
)

// claimPath is the repository path a citation names, or "" when it names none.
func claimPath(cited string) string {
	if cited == "claims" || strings.HasPrefix(cited, "claims/") {
		return claimsDir + strings.TrimPrefix(cited, "claims")
	}
	if cited == claimsDir || strings.HasPrefix(cited, claimsDir+"/") {
		return cited
	}
	return ""
}

// ---- what the registries hold ----------------------------------------------

func loadRFCs(t *Tree) ([]registries.RFC, error) {
	var out []registries.RFC
	for _, p := range t.WithExt(rfcDir, ".md") {
		// The folder's own README is prose about the records and not one.
		// Anything else that is not NNNN-words.md is a misnamed record, and
		// is an error rather than a file nobody loads.
		if path.Base(p) == "README.md" {
			continue
		}
		text, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		rfc, err := registries.ParseRFC(p, text)
		if err != nil {
			return nil, err
		}
		out = append(out, rfc)
	}
	return out, nil
}

// Claims is the claims registry, by number.
func Claims(t *Tree) ([]registries.Claim, error) {
	var out []registries.Claim
	for _, p := range t.WithExt(claimsDir, ".toml") {
		if strings.Contains(strings.TrimPrefix(p, claimsDir+"/"), "/") {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		claim, err := registries.ParseClaim(p, src)
		if err != nil {
			return nil, err
		}
		out = append(out, claim)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Number < out[j].Number })
	return out, nil
}

func loadIntents(t *Tree) ([]registries.Intent, error) {
	var out []registries.Intent
	dirs := map[string]map[string][]byte{}
	for _, p := range t.Under(intentDir) {
		rest := strings.TrimPrefix(p, intentDir+"/")
		parts := strings.SplitN(rest, "/", 2)
		if len(parts) != 2 || parts[0] == "0000-template" {
			continue
		}
		if dirs[parts[0]] == nil {
			dirs[parts[0]] = map[string][]byte{}
		}
		data, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		dirs[parts[0]][parts[1]] = data
	}
	for dir, files := range dirs {
		intent, err := registries.ParseIntent(intentDir+"/"+dir, files)
		if err != nil {
			return nil, err
		}
		out = append(out, intent)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// TODO is the task list, in the order TODO.md holds it.
func TODO(t *Tree) ([]registries.Task, error) {
	src, err := t.Read("TODO.md")
	if err != nil {
		return nil, err
	}
	return registries.ParseTODO(src)
}

// twice reports each number that two entries share.
func twice(kind string, numbers []string) []Finding {
	seen := map[string]bool{}
	var out []Finding
	for _, n := range numbers {
		if seen[n] {
			out = append(out, Finding{Rule: "registries", Msg: fmt.Sprintf("two %s are numbered %s, so the number names neither (RFC 0009)", kind, n)})
		}
		seen[n] = true
	}
	return out
}

// ---- lint-registries --------------------------------------------------------

var rfcCited = regexp.MustCompile(`\bRFC (\d{4})\b`)

func registriesCheck(t *Tree) ([]Finding, error) {
	rfcs, err := loadRFCs(t)
	if err != nil {
		return nil, err
	}
	claims, err := Claims(t)
	if err != nil {
		return nil, err
	}
	intents, err := loadIntents(t)
	if err != nil {
		return nil, err
	}
	var out []Finding
	have := map[string]bool{}
	var numbers []string
	for _, r := range rfcs {
		if r.Template {
			continue
		}
		have[r.Number] = true
		numbers = append(numbers, r.Number)
	}
	out = append(out, twice("RFCs", numbers)...)
	numbers = numbers[:0]
	for _, c := range claims {
		numbers = append(numbers, c.Number)
	}
	out = append(out, twice("claims", numbers)...)
	numbers = numbers[:0]
	for _, i := range intents {
		numbers = append(numbers, i.ID)
	}
	out = append(out, twice("intents", numbers)...)

	// Every citation names an entry. The template is not a document: its
	// title cites the number every record starts after.
	prose := append(t.WithExt("docs", ".md"), "TODO.md", "AGENTS.md", "README.md", "CONTRIBUTING.md")
	prose = append(prose, t.WithExt(claimsDir, ".toml")...)
	prose = append(prose, t.WithExt(intentDir, ".md")...)
	for _, p := range prose {
		if p == rfcDir+"/0000-template.md" {
			continue
		}
		text, err := t.Read(p)
		if err != nil {
			continue
		}
		for _, m := range rfcCited.FindAllSubmatchIndex(text, -1) {
			// A decision of F's is cited as `F's RFC 0089`. It numbers F's
			// records, not ours, and is not ours to check.
			if bytes.HasSuffix(text[:m[0]], []byte("F's ")) {
				continue
			}
			if number := string(text[m[2]:m[3]]); !have[number] {
				out = append(out, at(t, "registries", p, text, m[0], "cites RFC %s, and no RFC is numbered that. A citation has to name an entry to be one; one of F's is written `F's RFC %s`", number, number))
			}
		}
	}
	return out, nil
}

// ---- lint-claims ------------------------------------------------------------

var claimCited = regexp.MustCompile(`(records/)?claims/(\d{4})[a-z0-9-]*`)

func claimsCheck(t *Tree) ([]Finding, error) {
	claims, err := Claims(t)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var out []Finding
	for _, c := range claims {
		for _, problem := range registries.Problems(c, t.Has, func(command string) bool { return Commands[command] }) {
			out = append(out, Finding{Path: c.Path, Rule: "claims", Msg: problem})
		}
	}
	for _, p := range append(t.WithExt("docs", ".md"), "TODO.md", "README.md") {
		text, err := t.Read(p)
		if err != nil {
			continue
		}
		for _, m := range claimCited.FindAllIndex(text, -1) {
			cited := string(text[m[0]:m[1]])
			resolved := claimPath(cited)
			if resolved != "" && !t.Has(resolved) && !t.Has(claimed(t, resolved)) {
				out = append(out, at(t, "claims", p, text, m[0], "cites %s, which is not in the tree", cited))
			}
		}
	}
	return out, nil
}

// claimed finds the claim file a citation names with only its number and name,
// as `claims/0009-entry` is usually written.
func claimed(t *Tree, cited string) string {
	for _, c := range t.WithExt(claimsDir, ".toml") {
		if strings.HasPrefix(c, cited) {
			return c
		}
	}
	return cited
}

// ---- lint-snapshot ----------------------------------------------------------

const snapshotPath = claimsDir + "/snapshot.json"

func snapshot(t *Tree) ([]Finding, error) {
	claims, err := Claims(t)
	if err != nil {
		return nil, err
	}
	want, err := registries.Snapshot(claims)
	if err != nil {
		return nil, err
	}
	have, err := t.Read(snapshotPath)
	if err != nil {
		return []Finding{{Path: snapshotPath, Rule: "snapshot", Msg: "is missing; run `rx claims --snapshot`"}}, nil
	}
	if !bytes.Equal(bytes.TrimRight(have, "\n"), bytes.TrimRight(want, "\n")) {
		return []Finding{{Path: snapshotPath, Rule: "snapshot", Msg: "does not hold what the registry holds; run `rx claims --snapshot`"}}, nil
	}
	return nil, nil
}

// ---- lint-reproduce ---------------------------------------------------------

func reproduce(t *Tree) ([]Finding, error) {
	claims, err := Claims(t)
	if err != nil {
		return nil, err
	}
	names := map[string]bool{}
	for _, c := range claims {
		names[c.Name] = true
	}
	var out []Finding
	for _, c := range claims {
		fields := strings.Fields(c.Reproduce.Command)
		switch {
		case len(fields) < 2 || fields[0] != "rx" || !Commands[fields[1]]:
			out = append(out, Finding{Path: c.Path, Rule: "reproduce", Msg: fmt.Sprintf("reproduces with %q, which is not an `rx` command a stranger can run", c.Reproduce.Command)})
		case fields[1] == "claim" && (len(fields) < 3 || !names[fields[2]]):
			out = append(out, Finding{Path: c.Path, Rule: "reproduce", Msg: "reproduces a claim that is not in the registry"})
		}
	}
	return out, nil
}

// ---- lint-exits, lint-debt, lint-decomposition, lint-testing-status, lint-owed

const alwaysOn = "Always on"

// epochOf is the epoch a task's id names: `X0-B01` is in `X0`.
func epochOf(id string) string {
	return id[:strings.IndexByte(id, '-')]
}

// ---- lint-testing-status ----------------------------------------------------

// The page states the registry's size in words, and the check holds that
// number against the registry. F's own page was held to its registry the same
// way (its lint of the same name).
var statedEntries = regexp.MustCompile(`(\d+) entr(?:y|ies)`)

func testingStatus(t *Tree) ([]Finding, error) {
	claims, err := Claims(t)
	if err != nil {
		return nil, err
	}
	page, err := t.Read("docs/TESTING-STATUS.md")
	if err != nil {
		return nil, fmt.Errorf("docs/TESTING-STATUS.md: %w", err)
	}
	m := statedEntries.FindSubmatch(page)
	if m == nil {
		return []Finding{{
			Path: "docs/TESTING-STATUS.md",
			Rule: "testing-status",
			Msg:  "states no count of the claims registry; a page held to a registry says how many entries it holds",
		}}, nil
	}
	if stated, have := string(m[1]), len(claims); stated != fmt.Sprint(have) {
		return []Finding{{
			Path: "docs/TESTING-STATUS.md",
			Rule: "testing-status",
			Msg:  fmt.Sprintf("says the registry holds %s entries, and records/claims/ holds %d", stated, have),
		}}, nil
	}
	return nil, nil
}

// ---- lint-owed ---------------------------------------------------------------

// A row of the debt register: `### N. Words`, with the task that owes it a
// line or two below.
var (
	registerRow = regexp.MustCompile(`(?m)^### \d+\. `)
	registerID  = regexp.MustCompile("Task: `([A-Z][0-9]*-[A-Z0-9]+[a-z]?)`")
)

// Owed holds the register to the list, the other half of lint-debt: every row
// of docs/TECHNICAL-DEBT.md names a task of TODO.md, so the register cannot
// grow rows for tasks that were never stated, or keep rows whose task was
// renamed away.
func owed(t *Tree) ([]Finding, error) {
	tasks, err := TODO(t)
	if err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, task := range tasks {
		ids[task.ID] = true
	}
	register, err := t.Read(debtPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", debtPath, err)
	}
	var out []Finding
	for _, row := range registerRow.FindAllIndex(register, -1) {
		next := len(register)
		if m := registerRow.FindIndex(register[row[1]:]); m != nil {
			next = row[1] + m[0]
		}
		section := register[row[0]:next]
		m := registerID.FindSubmatch(section)
		if m == nil {
			out = append(out, Finding{
				Path: debtPath, Line: LineOf(register, row[0]), Rule: "owed",
				Msg: "a row of the register names no task; every row is kept by a task in TODO.md, or it is a sentence nobody is keeping",
			})
			continue
		}
		if !ids[string(m[1])] {
			out = append(out, Finding{
				Path: debtPath, Line: LineOf(register, row[0]), Rule: "owed",
				Msg: fmt.Sprintf("names %s, and no task is: a register row for a task that does not exist is a clause nobody keeps", m[1]),
			})
		}
	}
	return out, nil
}

func exits(t *Tree) ([]Finding, error) {
	tasks, err := TODO(t)
	if err != nil {
		return nil, err
	}
	ids := map[string]bool{}
	for _, task := range tasks {
		ids[task.ID] = true
	}
	var out []Finding
	for _, task := range tasks {
		where := Finding{Path: "TODO.md", Line: task.Line, Rule: "exits"}
		switch {
		case task.Section == alwaysOn && task.Cadence == "":
			out = append(out, where.with("is always on and carries no cadence, so it is a rule nobody is keeping"))
		case task.Section != alwaysOn && task.Exits == 0:
			out = append(out, where.with("has no exit. A task with no exit is a wish and does not belong on this list"))
		case task.Section != alwaysOn && task.Exits > 1:
			out = append(out, where.with("has %d exits, and a task closes once. An exit may gain a verdict and never change its words (F's RFC 0127); put the verdict in front of it", task.Exits))
		}
		for _, need := range task.Needs {
			if !ids[need] {
				out = append(out, Finding{Path: "TODO.md", Line: task.Line, Rule: "exits", Msg: fmt.Sprintf("needs %s, and no task is. A blocker nobody can find is a task that never becomes available", need)})
			}
		}
	}

	// A check the registry says is owed names the task that owes it, and that
	// task has to be one: otherwise the row is a way of not writing it.
	for _, c := range Registry() {
		if c.Status == Owed && !ids[c.Owed] {
			out = append(out, Finding{Path: "tools/rx/internal/policy/policy.go", Rule: "exits", Msg: fmt.Sprintf("the check %s is owed by %s, and no task is. A check nobody owes is a check nobody writes", c.Name, c.Owed)})
		}
	}
	return out, nil
}

// with returns the finding with a message.
func (f Finding) with(format string, args ...any) Finding {
	f.Msg = fmt.Sprintf(format, args...)
	return f
}

const debtPath = "docs/TECHNICAL-DEBT.md"

func debt(t *Tree) ([]Finding, error) {
	tasks, err := TODO(t)
	if err != nil {
		return nil, err
	}
	register, err := t.Read(debtPath)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", debtPath, err)
	}
	var out []Finding
	for _, task := range tasks {
		if task.Mark == "~" && !bytes.Contains(register, []byte(task.ID)) {
			out = append(out, Finding{Path: "TODO.md", Line: task.Line, Rule: "debt", Msg: "is marked [~] and has no row in " + debtPath + ". An owed task keeps its clause there; a dropped one says why in its reason"})
		}
	}
	return out, nil
}

func decomposition(t *Tree) ([]Finding, error) {
	tasks, err := TODO(t)
	if err != nil {
		return nil, err
	}
	done := map[string]bool{}
	counts := map[string]int{}
	for _, task := range tasks {
		if task.Mark == "x" {
			done[task.ID] = true
		}
	}
	for _, task := range tasks {
		for _, other := range tasks {
			if other.ID != task.ID && strings.HasPrefix(other.ID, task.ID) {
				counts[task.ID]++
			}
		}
	}
	var out []Finding
	for _, task := range tasks {
		if task.Size != "XL" || task.Mark != " " || !done[epochOf(task.ID)+"-00"] {
			continue
		}
		if counts[task.ID] < 5 {
			out = append(out, Finding{Path: "TODO.md", Line: task.Line, Rule: "decomposition", Msg: fmt.Sprintf("is XL in an epoch that is decomposed, and %d tasks extend its id. Five is what a decomposition is (F's R13, its RFC 0105)", counts[task.ID])})
		}
	}
	return out, nil
}

// ---- lint-schedules, lint-gate ----------------------------------------------

type workflow struct {
	// GitHub's key for what starts a workflow is `on`, and a YAML reader
	// that follows 1.1 takes that word for the boolean `true`. Either may
	// arrive, and the value is a mapping, a list or one word.
	On          any                       `yaml:"on"`
	OnAlso      any                       `yaml:"true"`
	Permissions map[string]any            `yaml:"permissions"`
	Jobs        map[string]map[string]any `yaml:"jobs"`
}

// triggers is what starts the workflow, under whichever key it arrived.
func (wf workflow) triggers() any {
	if wf.On != nil {
		return wf.On
	}
	return wf.OnAlso
}

func loadWorkflows(t *Tree) ([]string, map[string]workflow, error) {
	var paths []string
	byPath := map[string]workflow{}
	for _, p := range t.Under(".github/workflows") {
		if !strings.HasSuffix(p, ".yml") && !strings.HasSuffix(p, ".yaml") {
			continue
		}
		text, err := t.Read(p)
		if err != nil {
			return nil, nil, err
		}
		var wf workflow
		if err := yaml.Unmarshal(text, &wf); err != nil {
			return nil, nil, fmt.Errorf("%s: %w", p, err)
		}
		paths = append(paths, p)
		byPath[p] = wf
	}
	sort.Strings(paths)
	return paths, byPath, nil
}

// isScheduled says whether a workflow runs on a schedule.
func isScheduled(wf workflow) bool {
	switch on := wf.triggers().(type) {
	case map[string]any:
		_, ok := on["schedule"]
		return ok
	case []any:
		for _, it := range on {
			if it == "schedule" {
				return true
			}
		}
	case string:
		return on == "schedule"
	}
	return false
}

func opensPullRequests(wf workflow) bool {
	switch on := wf.triggers().(type) {
	case map[string]any:
		_, ok := on["pull_request"]
		return ok
	case []any:
		for _, it := range on {
			if it == "pull_request" {
				return true
			}
		}
	case string:
		return on == "pull_request"
	}
	return false
}

// mayOpenIssue says whether a job, or the workflow it is in, may write an issue.
func mayOpenIssue(wf workflow, job map[string]any) bool {
	for _, perms := range []map[string]any{wf.Permissions, anyMap(job["permissions"])} {
		if perms == nil {
			continue
		}
		if all, ok := perms["all"].(string); ok && all == "write-all" {
			return true
		}
		if issues, ok := perms["issues"].(string); ok && issues == "write" {
			return true
		}
	}
	return false
}

func anyMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	if m == nil {
		if inner, ok := v.(map[any]any); ok {
			m = map[string]any{}
			for k, val := range inner {
				m[fmt.Sprint(k)] = val
			}
		}
	}
	return m
}

func asList(v any) []string {
	switch list := v.(type) {
	case string:
		return []string{list}
	case []any:
		var out []string
		for _, it := range list {
			out = append(out, fmt.Sprint(it))
		}
		return out
	}
	return nil
}

// watches says whether a job's condition reads how the others ended.
func watches(job map[string]any) bool {
	cond, _ := job["if"].(string)
	return strings.Contains(cond, "always()") || strings.Contains(cond, "failure()") || strings.Contains(cond, "cancelled()")
}

func schedules(t *Tree) ([]Finding, error) {
	paths, byPath, err := loadWorkflows(t)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, p := range paths {
		wf := byPath[p]
		if !isScheduled(wf) {
			continue
		}

		// One job that runs after all the others whatever happened to them, and
		// may say so in an issue. Without it a red schedule is read by nobody
		// (F: docs/postmortem/0002 and 0003, and its RFC 0122).
		watched := false
		for name, job := range wf.Jobs {
			if !watches(job) || !mayOpenIssue(wf, job) || len(wf.Jobs) < 2 {
				continue
			}
			needs := map[string]bool{}
			for _, n := range asList(job["needs"]) {
				needs[n] = true
			}
			every := true
			for other := range wf.Jobs {
				if other != name && !needs[other] {
					every = false
				}
			}
			watched = watched || every
		}
		if !watched {
			out = append(out, Finding{Path: p, Rule: "schedules", Msg: "runs on a schedule with no job that watches every other job and can open an issue about a red run. A red schedule nobody reads is a defect nobody connects to its fix (F's RFC 0122)"})
		}
	}
	return out, nil
}

// The one command a session runs, which is what the gate runs.
const verifyCommand = "bazel test //..."

func gate(t *Tree) ([]Finding, error) {
	_, byPath, err := loadWorkflows(t)
	if err != nil {
		return nil, err
	}
	var out []Finding
	found := false
	for p, wf := range byPath {
		if !opensPullRequests(wf) {
			continue
		}
		found = true
		runs := false
		for _, job := range wf.Jobs {
			for _, step := range anySlice(job["steps"]) {
				for _, block := range asList(anyMap(step)["run"]) {
					for line := range strings.Lines(block) {
						if strings.Contains(line, verifyCommand) {
							runs = true
						}
					}
				}
			}
		}
		if !runs {
			out = append(out, Finding{Path: p, Rule: "gate", Msg: "opens on pull requests and never runs `" + verifyCommand + "`. What a session runs before asking for review is what the gate runs before merging"})
		}
	}
	if !found {
		out = append(out, Finding{Path: ".github/workflows", Rule: "gate", Msg: "no workflow opens on pull requests"})
	}
	return out, nil
}

func anySlice(v any) []map[string]any {
	list, _ := v.([]any)
	var out []map[string]any
	for _, it := range list {
		if m, ok := it.(map[string]any); ok {
			out = append(out, m)
		} else if m, ok := it.(map[any]any); ok {
			out = append(out, anyMap(m))
		}
	}
	return out
}
