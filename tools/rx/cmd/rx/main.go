// SPDX-License-Identifier: Apache-2.0 OR MIT

// Command rx is the part of the tooling that reads a file's contents: the
// policy checks, the registries, the map from F to rex, and the machine.
//
// Everything about the build graph, the toolchains and what depends on what is
// Bazel's, and this never repeats it. A rule of thumb, written down in
// AGENTS.md: if it needs the contents of a file it is here; if it needs the
// dependency graph it is a BUILD file.
//
// Exit status: 0 for pass, 1 for a check that failed, 2 for a wrong call, and
// 3 for a stage that cannot run because something it needs is not there. A
// caller must be able to tell "the tree is wrong" from "this machine cannot
// build it yet".
package main

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"example.invalid/rex/tools/rx/internal/audit"
	"example.invalid/rex/tools/rx/internal/base"
	"example.invalid/rex/tools/rx/internal/doctor"
	"example.invalid/rex/tools/rx/internal/evals"
	"example.invalid/rex/tools/rx/internal/hooks"
	"example.invalid/rex/tools/rx/internal/policy"
	"example.invalid/rex/tools/rx/internal/port"
	"example.invalid/rex/tools/rx/internal/registries"
)

const (
	pass    = 0
	failed  = 1
	usage   = 2
	blocked = 3
)

const help = `rx <command>

The tool for everything that reads a file's contents. The build is Bazel's:
bazel test //... is the one command a session runs.

  lint [check...]      Every policy check, or these. Each is listed with what
                       it answers in F's xtask, and a check rex has not
                       written yet is listed as owed, never left out.
  lint -build-file     Print tools/rx/lint/BUILD.bazel, which makes each
                       check a Bazel test; -write writes it.
  todo [epoch]         What is available to start now, ranked by what it unblocks.
  claims               The claims registry. -snapshot rewrites
                       records/claims/snapshot.json.
  claim <name>         One claim, its threshold, and the machine it needs.
  port map             F's crates, what each holds that a port must carry, and
                       the route and status of each twin (port/map.toml).
  port scan [crate]    Where a crate of F uses what Rattle refuses or must prove.
  port status          For each twin, which of F's files it holds and which moved.
  port import <crate>  Bring F's sources into a twin, as .rs in Rattle's Rust
                       dialect. -write does it; without it, says what it would.
  doctor               Whether this machine can build rex, against
                       tools/toolchain/pin.toml. -record writes the lock.
  audit [crate…]       The contracts, read as a person has to (REVIEW.md, 4):
                       what to read to trust each crate, where a contract says
                       less than it seems to, and what it owes. The three
                       layers, or these crates. -full writes what each cited
                       definition says; -json writes one document.

--root DIR names the checkout; otherwise REX_ROOT, then the directory bazel run
names, then the one above. --strict makes an owed check fail. F is read at
$REX_F, or at a directory named f beside this checkout.
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, help)
		return usage
	}
	name, rest := args[0], args[1:]
	command, ok := map[string]func([]string, io.Writer, io.Writer) int{
		"help":             cmdHelp,
		"lint":             cmdLint,
		"todo":             cmdTodo,
		"claims":           cmdClaims,
		"claim":            cmdClaim,
		"port":             cmdPort,
		"doctor":           cmdDoctor,
		"audit":            cmdAudit,
		"version":          cmdVersion,
		"eval":             cmdEval,
		"guard":            cmdGuard,
		"licence-reminder": cmdLicenceReminder,
	}[name]
	if !ok {
		fmt.Fprintf(stderr, "rx: `%s` is not a command. `rx help` lists them.\n", name)
		return usage
	}
	return command(rest, stdout, stderr)
}

func cmdHelp(args []string, stdout, stderr io.Writer) int {
	fmt.Fprint(stdout, help)
	return pass
}

func cmdVersion(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stdout, "rx (rex) 0.0.1, Apache-2.0 OR MIT")
	return pass
}

// flags is the set every command that reads the tree takes.
type flags struct {
	fs   *flag.FlagSet
	root string
}

func newFlags(name string, stderr io.Writer) *flags {
	f := &flags{fs: flag.NewFlagSet(name, flag.ContinueOnError)}
	f.fs.SetOutput(stderr)
	f.fs.StringVar(&f.root, "root", "", "the checkout to read")
	return f
}

// parse returns a status to exit with, or -1 to go on.
func (f *flags) parse(args []string) int {
	if err := f.fs.Parse(args); err != nil {
		return usage
	}
	return -1
}

func (f *flags) repo() (base.Repo, error) {
	return base.Locate(f.root)
}

// ---- lint -------------------------------------------------------------------

func cmdLint(args []string, stdout, stderr io.Writer) int {
	f := newFlags("lint", stderr)
	strict := f.fs.Bool("strict", false, "a check that is owed fails too")
	buildFile := f.fs.Bool("build-file", false, "print tools/rx/lint/BUILD.bazel and exit")
	write := f.fs.Bool("write", false, "with -build-file, write it instead of printing")
	if code := f.parse(args); code >= 0 {
		return code
	}
	if *buildFile {
		text := policy.LintBuildFile()
		if !*write {
			fmt.Fprint(stdout, text)
			return pass
		}
		repo, err := f.repo()
		if err != nil {
			fmt.Fprintln(stderr, "rx lint:", err)
			return blocked
		}
		if err := os.MkdirAll(repo.Path("tools/rx/lint"), 0o755); err != nil {
			fmt.Fprintln(stderr, "rx lint:", err)
			return failed
		}
		if err := os.WriteFile(repo.Path("tools/rx/lint/BUILD.bazel"), []byte(text), 0o644); err != nil {
			fmt.Fprintln(stderr, "rx lint:", err)
			return failed
		}
		fmt.Fprintln(stdout, "wrote tools/rx/lint/BUILD.bazel")
		return pass
	}

	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx lint: "+err.Error()+"\nA whole-tree check reads the checkout itself: `bazel run //tools/rx/cmd/rx -- lint`, or pass --root.")
		return blocked
	}
	tree, err := policy.Open(repo)
	if err != nil {
		fmt.Fprintln(stderr, "rx lint:", err)
		return failed
	}
	checks := policy.Registry()
	if wanted := f.fs.Args(); len(wanted) > 0 {
		checks = nil
		for _, name := range wanted {
			c, ok := policy.Find(name)
			if !ok {
				fmt.Fprintf(stderr, "rx lint: no check is named `%s`. `rx lint` lists them.\n", name)
				return usage
			}
			checks = append(checks, *c)
		}
	}

	run, bad, owed, superseded := 0, 0, 0, 0
	for _, c := range checks {
		switch c.Status {
		case policy.Owed:
			owed++
			fmt.Fprintf(stdout, "%-22s owed        %s: %s\n", c.Name, c.Owed, c.Summary)
		case policy.Superseded:
			superseded++
			fmt.Fprintf(stdout, "%-22s superseded %s\n", c.Name, c.Why)
		default:
			run++
			findings, err := c.Run(tree)
			if err != nil {
				bad++
				fmt.Fprintf(stdout, "%-22s ERROR       %v\n", c.Name, err)
				continue
			}
			if len(findings) == 0 {
				fmt.Fprintf(stdout, "%-22s ok          %s\n", c.Name, c.Summary)
				continue
			}
			bad++
			fmt.Fprintf(stdout, "%-22s FAILED      %s\n", c.Name, c.Summary)
			for _, finding := range findings {
				fmt.Fprintf(stdout, "    %s\n", finding)
			}
		}
	}

	fmt.Fprintf(stdout, "\nlint: %d run, %d failed, %d owed, %d superseded.\n", run, bad, owed, superseded)
	switch {
	case bad > 0:
		return failed
	case owed > 0 && *strict:
		fmt.Fprintln(stdout, "owed checks fail under --strict; each names the task that owes it in TODO.md.")
		return failed
	case owed > 0:
		fmt.Fprintln(stdout, "Owed checks are not written yet. `bazel test //...` does not say all green until they are.")
	}
	return pass
}

// ---- todo -------------------------------------------------------------------

func cmdTodo(args []string, stdout, stderr io.Writer) int {
	f := newFlags("todo", stderr)
	if code := f.parse(args); code >= 0 {
		return code
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx todo:", err)
		return blocked
	}
	tree, err := policy.Open(repo)
	if err != nil {
		fmt.Fprintln(stderr, "rx todo:", err)
		return failed
	}
	tasks, err := policy.TODO(tree)
	if err != nil {
		fmt.Fprintln(stderr, "rx todo:", err)
		return failed
	}
	unblocks := registries.Unblocks(tasks)
	epoch := ""
	if f.fs.NArg() > 0 {
		epoch = f.fs.Arg(0)
	}
	var open []registries.Task
	done, waiting := 0, 0
	for _, task := range tasks {
		switch {
		case task.Mark == "x" || task.Mark == "~":
			// Done, or owed: both are closed as work, and neither is a row
			// in a list of what to start.
			done++
		case epoch != "" && epochOf(task.ID) != epoch:
		case registries.Available(tasks, task.ID):
			open = append(open, task)
		default:
			waiting++
		}
	}
	sort.Slice(open, func(i, j int) bool {
		if unblocks[open[i].ID] != unblocks[open[j].ID] {
			return unblocks[open[i].ID] > unblocks[open[j].ID]
		}
		return open[i].ID < open[j].ID
	})
	fmt.Fprintf(stdout, "%-10s %-4s %-9s %s\n", "task", "size", "unblocks", "title")
	for _, task := range open {
		fmt.Fprintf(stdout, "%-10s %-4s %-9d %s\n", task.ID, task.Size, unblocks[task.ID], task.Title)
	}
	fmt.Fprintf(stdout, "\ntodo: %d done, %d available now, %d waiting", done, len(open), waiting)
	if epoch != "" {
		fmt.Fprintf(stdout, " (epoch %s)", epoch)
	}
	fmt.Fprintln(stdout)
	return pass
}

// epochOf is the epoch a task's id names: `X0-B01` is in `X0`.
func epochOf(id string) string {
	return id[:strings.IndexByte(id, '-')]
}

// ---- claims -----------------------------------------------------------------

const claimsDir = "records/claims"

func cmdClaims(args []string, stdout, stderr io.Writer) int {
	f := newFlags("claims", stderr)
	snapshot := f.fs.Bool("snapshot", false, "rewrite records/claims/snapshot.json from the registry")
	if code := f.parse(args); code >= 0 {
		return code
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx claims:", err)
		return blocked
	}
	tree, err := policy.Open(repo)
	if err != nil {
		fmt.Fprintln(stderr, "rx claims:", err)
		return failed
	}
	claims, err := policy.Claims(tree)
	if err != nil {
		fmt.Fprintln(stderr, "rx claims:", err)
		return failed
	}
	if *snapshot {
		text, err := registries.Snapshot(claims)
		if err != nil {
			fmt.Fprintln(stderr, "rx claims:", err)
			return failed
		}
		if err := os.MkdirAll(repo.Path(claimsDir), 0o755); err != nil {
			fmt.Fprintln(stderr, "rx claims:", err)
			return failed
		}
		if err := os.WriteFile(repo.Path(claimsDir, "snapshot.json"), text, 0o644); err != nil {
			fmt.Fprintln(stderr, "rx claims:", err)
			return failed
		}
		fmt.Fprintf(stdout, "wrote %s: %d claims\n", claimsDir+"/snapshot.json", len(claims))
		return pass
	}
	fmt.Fprintf(stdout, "%-5s %-30s %-8s %-4s %s\n", "no.", "name", "status", "ms", "primary metric")
	for _, c := range claims {
		fmt.Fprintf(stdout, "%-5s %-30s %-8s %-4s %s\n", c.Number, c.Name, c.Status, c.Milestone, c.Metrics.Primary)
	}
	fmt.Fprintf(stdout, "\nclaims: %d registered. A number is recorded only on a machine that can defend it (claims/README.md).\n", len(claims))
	return pass
}

func cmdClaim(args []string, stdout, stderr io.Writer) int {
	f := newFlags("claim", stderr)
	if code := f.parse(args); code >= 0 {
		return code
	}
	if f.fs.NArg() != 1 {
		fmt.Fprintln(stderr, "usage: rx claim <name>")
		return usage
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx claim:", err)
		return blocked
	}
	tree, err := policy.Open(repo)
	if err != nil {
		fmt.Fprintln(stderr, "rx claim:", err)
		return failed
	}
	claims, err := policy.Claims(tree)
	if err != nil {
		fmt.Fprintln(stderr, "rx claim:", err)
		return failed
	}
	for _, c := range claims {
		if c.Name != f.fs.Arg(0) {
			continue
		}
		fmt.Fprintf(stdout, "%s %s (%s, %s)\n\n%s\n\n", c.Number, c.Name, c.Status, c.Milestone, strings.TrimSpace(c.Statement))
		metrics := sortKeys(c.Threshold)
		for _, m := range metrics {
			for bound, value := range c.Threshold[m] {
				fmt.Fprintf(stdout, "%-20s %-6s %v\n", m, bound, value)
			}
		}
		fmt.Fprintf(stdout, "\nReproduce: %s\nMachine:   %s\n", c.Reproduce.Command, c.Hardware.Runner)

		// No workload of rex has been built: nothing measures anything yet.
		// Saying so is the honest result; a number printed here would be a
		// number nothing measured (records/claims/README.md).
		fmt.Fprintln(stdout, "\nblocked: no workload of rex has been built, so nothing measures this claim yet.")
		fmt.Fprintln(stdout, "It is inherited from F with its subsystem and is owed with that subsystem's port (port/map.toml).")
		return blocked
	}
	fmt.Fprintf(stderr, "rx claim: no claim is named `%s`.\n", f.fs.Arg(0))
	return usage
}

func sortKeys(m map[string]map[string]float64) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// ---- port -------------------------------------------------------------------

// fRoot is where F is: $REX_F, or a sibling of this checkout named f.
func fRoot(repo base.Repo) string {
	if dir := os.Getenv("REX_F"); dir != "" {
		return dir
	}
	return filepath.Clean(filepath.Join(repo.Root, "..", "f"))
}

var crateLine = regexp.MustCompile(`(?m)^\s*name\s*=\s*"(rx_\w+)"`)

// crateDirs maps each `rx_` target to the directory that declares it.
func crateDirs(repo base.Repo) map[string]string {
	dirs := map[string]string{}
	files, _ := repo.Files("", "BUILD.bazel")
	for _, file := range files {
		src, err := repo.Read(file)
		if err != nil {
			continue
		}
		for _, m := range crateLine.FindAllStringSubmatch(string(src), -1) {
			if _, seen := dirs[m[1]]; !seen {
				dirs[m[1]] = path.Dir(file)
			}
		}
	}
	return dirs
}

func cmdPort(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "usage: rx port <map|scan|status|import> [crate] [-write]")
		return usage
	}
	f := newFlags("port "+args[0], stderr)

	// `-write` is taken out of the arguments wherever it stands, because the
	// documented form puts it after the crate's name and the flag package
	// stops at the first positional argument.
	write := false
	rest := make([]string, 0, len(args))
	for _, a := range args[1:] {
		if a == "-write" || a == "--write" {
			write = true
			continue
		}
		rest = append(rest, a)
	}
	if code := f.parse(rest); code >= 0 {
		return code
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx port:", err)
		return blocked
	}
	crates, err := port.LoadF(fRoot(repo))
	if err != nil {
		fmt.Fprintln(stderr, "rx port: F could not be read at "+fRoot(repo)+": "+err.Error()+"\nSet REX_F to F's checkout.")
		return blocked
	}
	src, err := repo.Read("port/map.toml")
	if err != nil {
		fmt.Fprintln(stderr, "rx port: port/map.toml:", err)
		return failed
	}
	m, err := port.LoadMap(src)
	if err != nil {
		fmt.Fprintln(stderr, "rx port:", err)
		return failed
	}
	dirs := crateDirs(repo)
	row := func(dir string) *port.Crate {
		for i := range m.Crates {
			if m.Crates[i].F == dir {
				return &m.Crates[i]
			}
		}
		return nil
	}

	switch args[0] {
	case "map":
		fmt.Fprintf(stdout, "%-18s %-6s %-5s %-4s %-8s %-9s %s\n", "F crate", "lines", "files", "kind", "route", "status", "what a port must carry")
		for _, c := range crates {
			port.RenderCrate(stdout, c, row(c.Dir))
		}
		for _, gap := range m.Gaps(crates, func(rex string) bool { return dirs[rex] != "" }) {
			fmt.Fprintf(stdout, "gap: %s\n", gap)
		}
		return pass

	case "scan":
		for _, c := range crates {
			if f.fs.NArg() > 0 && c.Dir != f.fs.Arg(0) {
				continue
			}
			fmt.Fprintf(stdout, "%s (%s): %d lines in %d files, kind %s\n", c.Dir, c.Name, c.LOC, c.Files, c.Summary.Class)
			for _, construct := range sortedConstructs(c.Summary.Construct) {
				fmt.Fprintf(stdout, "    %-18s %d\n", construct, c.Summary.Construct[construct])
			}
			if f.fs.NArg() > 0 {
				scanFiles(stdout, fRoot(repo), c.Dir)
			}
		}
		if f.fs.NArg() > 0 && !knownDir(crates, f.fs.Arg(0)) {
			fmt.Fprintf(stderr, "rx port scan: `%s` is not a crate of F.\n", f.fs.Arg(0))
			return usage
		}
		return pass

	case "status":
		fmt.Fprintf(stdout, "%-18s %-10s %-9s %s\n", "F crate", "route", "status", "files in the twin")
		for _, r := range m.Crates {
			if r.Route == port.RouteReplaced || r.Route == port.RouteDeferred {
				fmt.Fprintf(stdout, "%-18s %-10s %-9s %s\n", r.F, r.Route, r.Status, "not ported: "+r.Note)
				continue
			}
			dir := dirs[r.Rex[0]]
			if dir == "" {
				fmt.Fprintf(stdout, "%-18s %-10s %-9s no directory declares %s\n", r.F, r.Route, r.Status, r.Rex[0])
				continue
			}
			plan, err := port.PlanImport(fRoot(repo), r.F, dir, held(repo), repo.Read)
			if err != nil {
				fmt.Fprintf(stdout, "%-18s %-10s %-9s %s\n", r.F, r.Route, r.Status, err)
				continue
			}
			text := fmt.Sprintf("%d of %d of F's files held", countHeld(plan), len(plan))
			if d := port.Drift(plan); len(d) > 0 {
				text += fmt.Sprintf(", %d moved on from F", len(d))
			}
			fmt.Fprintf(stdout, "%-18s %-10s %-9s %s\n", r.F, r.Route, r.Status, text)
		}
		return pass

	case "import":
		if f.fs.NArg() != 1 {
			fmt.Fprintln(stderr, "usage: rx port import <crate of F> [-write]")
			return usage
		}
		r := row(f.fs.Arg(0))
		if r == nil || len(r.Rex) == 0 {
			fmt.Fprintf(stderr, "rx port import: `%s` is not a crate of F with a twin in port/map.toml.\n", f.fs.Arg(0))
			return usage
		}
		dir, twin := dirs[r.Rex[0]], r.Rex[0]
		if dir == "" {
			fmt.Fprintf(stderr, "rx port import: no directory declares %s. The twin comes first: a BUILD file with rx_library(name = \"%s\").\n", twin, twin)
			return blocked
		}
		plan, err := port.PlanImport(fRoot(repo), r.F, dir, held(repo), repo.Read)
		if err != nil {
			fmt.Fprintln(stderr, "rx port import:", err)
			return failed
		}
		for _, file := range plan {
			fmt.Fprintf(stdout, "%-8s %s\n", fileState(file), file.To)
		}
		if !write {
			fmt.Fprintf(stdout, "\n%d files would be brought in. -write does it; nothing that differs is overwritten.\n", len(plan))
			return pass
		}
		// The dialect adjustment, from the map: F's crate names become rex's
		// in paths, alloc is std, and a Debug derive brings its import. Every
		// file it touches shows as moved on from F in `rx port status`, which
		// is what a port in progress looks like.
		table := map[string]string{}
		for _, c := range crates {
			if r := row(c.Dir); r != nil && len(r.Rex) > 0 {
				table[port.FCodeName(c.Dir)] = r.Rex[0]
			}
		}
		skipped, err := port.ApplyImportAdjusted(plan, func(d string) error { return os.MkdirAll(repo.Path(d), 0o755) }, func(p string, data []byte) error { return os.WriteFile(repo.Path(p), data, 0o644) }, func(data []byte) []byte {
			return port.DialectAdjust(data, table)
		})
		if err != nil {
			fmt.Fprintln(stderr, "rx port import:", err)
			return failed
		}
		fmt.Fprintf(stdout, "\nbrought %d files into %s. They are Rust in Rattle's dialect until each is proved; `bazel build //%s:%s` says what refuses.\n", len(plan)-len(skipped), dir, dir, twin)
		return pass
	}
	fmt.Fprintf(stderr, "rx port: `%s` is not map, scan, status or import.\n", args[0])
	return usage
}

// scanFiles lists, file by file, where a crate of F uses what Rattle refuses
// or must prove.
func scanFiles(out io.Writer, froot, dir string) {
	root := filepath.Join(froot, filepath.FromSlash(dir))
	filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "proofs" || d.Name() == "tests" || d.Name() == "benches" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(p, ".rs") {
			return nil
		}
		src, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		for _, hit := range port.ScanRust(p, src) {
			rel, _ := filepath.Rel(froot, p)
			fmt.Fprintf(out, "    %s:%d %s\n", filepath.ToSlash(rel), hit.Line, hit.Construct)
		}
		return nil
	})
}

// held says whether a file of a twin is a port in progress. A slot's
// placeholder, which still carries the `rex:skeleton` line near its top, is
// not one: F's file replaces it, and a file without the line is never touched.
func held(repo base.Repo) func(string) bool {
	return func(p string) bool {
		data, err := repo.Read(p)
		if err != nil {
			return false
		}
		return !bytes.Contains(data[:min(len(data), 256)], []byte("rex:skeleton"))
	}
}

func fileState(file port.ImportFile) string {
	switch {
	case file.Same:
		return "same"
	case file.Exists:
		return "differs"
	}
	return "new"
}

func countHeld(plan []port.ImportFile) int {
	n := 0
	for _, f := range plan {
		if f.Exists {
			n++
		}
	}
	return n
}

func knownDir(crates []port.FCrate, dir string) bool {
	for _, c := range crates {
		if c.Dir == dir {
			return true
		}
	}
	return false
}

func sortedConstructs(counts map[string]int) []string {
	out := make([]string, 0, len(counts))
	for k := range counts {
		out = append(out, k)
	}
	sort.Slice(out, func(i, j int) bool {
		if counts[out[i]] != counts[out[j]] {
			return counts[out[i]] > counts[out[j]]
		}
		return out[i] < out[j]
	})
	return out
}

// ---- doctor -----------------------------------------------------------------

func cmdDoctor(args []string, stdout, stderr io.Writer) int {
	f := newFlags("doctor", stderr)
	record := f.fs.Bool("record", false, "write toolchain/rattle.lock with the compiler this machine built")
	if code := f.parse(args); code >= 0 {
		return code
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx doctor:", err)
		return blocked
	}
	src, err := repo.Read("tools/toolchain/pin.toml")
	if err != nil {
		fmt.Fprintln(stderr, "rx doctor:", err)
		return failed
	}
	pin, err := doctor.LoadPin(src)
	if err != nil {
		fmt.Fprintln(stderr, "rx doctor: tools/toolchain/pin.toml:", err)
		return failed
	}
	if *record {
		lock, err := doctor.Record(repo, pin)
		if err != nil {
			fmt.Fprintln(stderr, "rx doctor:", err)
			return blocked
		}
		fmt.Fprintf(stdout, "wrote tools/toolchain/rattle.lock: sha256 %s at %s\n", lock.SHA256, lock.Commit)
		return pass
	}
	rows := doctor.Check(repo, pin)
	worst := pass
	fmt.Fprintf(stdout, "%-18s %-9s %-44s %s\n", "what", "state", "found", "need")
	for _, r := range rows {
		fmt.Fprintf(stdout, "%-18s %-9s %-44s %s\n", r.What, r.State, r.Found, r.Need)
		if r.State == doctor.Missing && r.Blocks != "" {
			fmt.Fprintf(stdout, "%-18s %-9s blocks: %s\n", "", "", r.Blocks)
		}
		if r.State == doctor.Missing {
			worst = blocked
		}
	}
	verdict := map[int]string{
		pass:    "this machine can build what the tree holds today",
		blocked: "something is missing; each row above says what it blocks",
	}[worst]
	fmt.Fprintf(stdout, "\ndoctor: %s\n", verdict)
	return worst
}

// ---- audit: the contracts, read as a person has to ---------------------------

// cmdAudit reads the contracts of the crates named — or of the three layers —
// as REVIEW.md asks a person to: what there is to read to trust a crate, where
// a contract says less than it seems to, and what it owes (internal/audit). A
// name is a crate's directory, as `kernel/abi`. The exit is the report's: 0
// when every contract was read and none misleads, 1 when one does and no
// allowance in tools/policy/contracts.toml covers it, and 3 when something
// could not be read.
func cmdAudit(args []string, stdout, stderr io.Writer) int {
	f := newFlags("audit", stderr)
	full := f.fs.Bool("full", false, "write what each cited definition says, and not only where it stands")
	asJSON := f.fs.Bool("json", false, "write one JSON document")
	if code := f.parse(args); code >= 0 {
		return code
	}
	repo, err := f.repo()
	if err != nil {
		fmt.Fprintln(stderr, "rx audit: "+err.Error()+"\nIt reads the checkout itself: `bazel run //tools/rx/cmd/rx -- audit`, or pass --root.")
		return blocked
	}
	tree, err := policy.Open(repo)
	if err != nil {
		fmt.Fprintln(stderr, "rx audit:", err)
		return failed
	}
	under := f.fs.Args()
	if len(under) == 0 {
		under = policy.ContractLayers
	}
	for _, dir := range under {
		if len(tree.Under(dir)) == 0 {
			fmt.Fprintf(stderr, "rx audit: `%s` holds nothing in the tree.\n", dir)
			return usage
		}
	}
	r, allow, err := policy.Audit(tree, under)
	if err != nil {
		fmt.Fprintln(stderr, "rx audit:", err)
		return blocked
	}
	if len(r.Crates) == 0 {
		fmt.Fprintf(stderr, "rx audit: no crate stands under %s.\n", strings.Join(under, ", "))
		return blocked
	}
	if *asJSON {
		data, err := r.JSON(allow)
		if err != nil {
			fmt.Fprintln(stderr, "rx audit:", err)
			return failed
		}
		fmt.Fprintln(stdout, string(data))
	} else {
		fmt.Fprint(stdout, r.Text(audit.Options{Full: *full}, allow))
	}
	return r.Status(allow)
}

// ---- the hooks' two filters (X0-B11) ----------------------------------------

// cmdGuard is .claude/settings.json's PreToolUse filter: the event on stdin,
// exit 2 with the reason on stderr when the edit is of a protected path,
// exit 0 otherwise. It fails open, and it is not in the help: a session does
// not call it, a hook does.
func cmdGuard(args []string, stdout, stderr io.Writer) int {
	stdin, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 0
	}
	return hooks.Guard(stdin)
}

// cmdLicenceReminder is the PostToolUse filter: a one-line reminder when a
// written source file lacks its licence line, silence otherwise, always
// exit 0 — PostToolUse cannot deny, and `rx lint licensing` is the check.
func cmdLicenceReminder(args []string, stdout, stderr io.Writer) int {
	stdin, err := io.ReadAll(os.Stdin)
	if err != nil {
		return 0
	}
	if line := hooks.LicenceReminder(stdin); line != "" {
		fmt.Fprintln(stderr, line)
	}
	return 0
}

// ---- cmdEval: the agent-evaluation suite (X0-B10) ---------------------------

func cmdEval(args []string, stdout, stderr io.Writer) int {
	repo, err := base.Locate("")
	if err != nil {
		fmt.Fprintln(stderr, "rx eval:", err)
		return blocked
	}
	suiteSrc, err := repo.Read("records/evals/suite.toml")
	if err != nil {
		fmt.Fprintln(stderr, "rx eval:", err)
		return failed
	}
	suite, err := evals.LoadSuite(suiteSrc)
	if err != nil {
		fmt.Fprintln(stderr, "rx eval:", err)
		return failed
	}
	driverSrc, driverErr := repo.Read("records/evals/driver.toml")
	driver := evals.LoadDriver(driverSrc, driverErr)

	taskFiles, err := repo.Files("records/evals/"+evals.TasksDir, ".toml")
	if err != nil {
		fmt.Fprintln(stderr, "rx eval:", err)
		return failed
	}
	if len(taskFiles) == 0 {
		fmt.Fprintln(stderr, "rx eval: no tasks under records/evals/tasks/")
		return failed
	}

	// One driver process per task would re-pay its start-up; the suite's
	// prompts go to one driver run each, in the tasks' order.
	passed, ran := 0, 0
	for _, file := range taskFiles {
		name := strings.TrimSuffix(filepath.Base(file), ".toml")
		src, err := repo.Read(file)
		if err != nil {
			fmt.Fprintln(stderr, "rx eval:", err)
			return failed
		}
		task, err := evals.LoadTask(name, src)
		if err != nil {
			fmt.Fprintln(stderr, "rx eval:", err)
			return failed
		}
		ran++
		answer, err := evals.RunDriver(driver, task.Prompt)
		if err != nil {
			fmt.Fprintln(stderr, "rx eval:", err)
			return blocked
		}
		verdict := "fail"
		if evals.Grade(task, answer) {
			verdict = "pass"
			passed++
		}
		fmt.Fprintf(stdout, "%-46s %s\n", task.Name, verdict)
	}

	rate := float64(passed) / float64(ran)
	fmt.Fprintf(stdout, "\neval: %d of %d passed (%.0f%%); the floor is %.0f%%\n", passed, ran, rate*100, suite.MinPassRate*100)
	if rate < suite.MinPassRate {
		fmt.Fprintln(stdout, "the suite is below its floor; the agent configuration changed something the tasks defend")
		return failed
	}
	return pass
}
