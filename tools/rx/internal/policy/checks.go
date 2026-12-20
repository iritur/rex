// SPDX-License-Identifier: Apache-2.0 OR MIT

package policy

import (
	"bytes"
	"fmt"
	"go/format"
	"path"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/BurntSushi/toml"

	"example.invalid/rex/tools/rx/internal/syntax"
)

// ---- lint-determinism -------------------------------------------------------

type allowance struct {
	Token  string `toml:"token"`
	Path   string `toml:"path"`
	Reason string `toml:"reason"`
}

type allowFile struct {
	Allow []allowance `toml:"allow"`
}

const determinismFile = "tools/policy/determinism.toml"

// nondeterminism names what nothing in the operating system may touch, and
// why. It is F's list (its CONTRIBUTING.md and RFC 0004), kept whole, and the
// reason each entry gives is what a person who wants to disagree with it needs.
var nondeterminism = []struct{ token, why string }{
	{"HashMap", "iteration order is seeded per process"},
	{"HashSet", "iteration order is seeded per process"},
	{"f32", "two processors need not agree on them, and one run is repeated exactly"},
	{"f64", "two processors need not agree on them, and one run is repeated exactly"},
	{"rdtsc", "the clock is read through Env"},
	{"thread_rng", "randomness comes through Env"},
	{"Instant::now", "the clock is read through Env"},
	{"SystemTime::now", "the clock is read through Env"},
	{"clock_gettime", "the clock is read through Env"},
	{"getrandom", "randomness comes through Env"},
	{"fn_addr", "an address is not a value another run reproduces"},
}

func determinism(t *Tree) ([]Finding, error) {
	var allow allowFile
	if data, err := t.Read(determinismFile); err == nil {
		if err := toml.Unmarshal(data, &allow); err != nil {
			return nil, fmt.Errorf("%s: %w", determinismFile, err)
		}
	}
	var out []Finding
	for _, p := range t.Sources() {
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		code, _ := t.Code(p)
		for _, b := range nondeterminism {
			for _, m := range tokenPattern(b.token).FindAllIndex(code, -1) {
				if permitted(allow.Allow, b.token, p) {
					continue
				}
				out = append(out, at(t, "determinism", p, src, m[0], "%s: %s. A call site that has to exist gets an entry in %s with its reason, which is a reviewable diff", b.token, b.why, determinismFile))
			}
		}
	}
	return out, nil
}

var patterns = map[string]*regexp.Regexp{}

// tokenPattern matches a token at word boundaries.
func tokenPattern(token string) *regexp.Regexp {
	if re, ok := patterns[token]; ok {
		return re
	}
	re := regexp.MustCompile(`\b` + regexp.QuoteMeta(token) + `\b`)
	patterns[token] = re
	return re
}

// permitted says whether an allow-list entry names this token in this file.
func permitted(allow []allowance, token, p string) bool {
	for _, a := range allow {
		if a.Token == token && (p == a.Path || strings.HasPrefix(p, a.Path+"/")) {
			return true
		}
	}
	return false
}

// ---- lint-licensing ---------------------------------------------------------

// needsHeader names the kinds of file that start with what they are licensed
// under, and the comment leader each writes it behind. F's rule, in its
// CLAUDE.md: every file starts with the line.
var needsHeader = map[string]string{
	".rs": "//", ".rt": "//", ".antt": "--", ".go": "//", ".ld": "/*",
	".S": "//", ".s": "#", ".sh": "#", ".bzl": "#", ".bazel": "#",
}

const (
	ours     = "SPDX-License-Identifier: Apache-2.0 OR MIT"
	upstream = "SPDX-License-Identifier: Apache-2.0"
)

// anImport is a path into the tree of imported code.
var anImport = regexp.MustCompile(`third_party/`)

// commented says whether a line is a comment in leader syntax saying exactly
// text. Equality, not a prefix: `Apache-2.0 OR MIT` starts with
// `Apache-2.0`, and what is imported is not ours to add the OR to.
func commented(line []byte, leader, text string) bool {
	s := strings.TrimSpace(string(line))
	switch leader {
	case "/*":
		s = strings.TrimSpace(strings.TrimPrefix(s, "/*"))
		s = strings.TrimSpace(strings.TrimSuffix(s, "*/"))
	default:
		if !strings.HasPrefix(s, leader) {
			return false
		}
		s = strings.TrimSpace(s[len(leader):])
	}
	return s == text
}

func licensing(t *Tree) ([]Finding, error) {
	var out []Finding
	for _, p := range t.files {
		leader, needs := needsHeader[Ext(p)]
		if !needs {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		first, _, _ := bytes.Cut(src, []byte{'\n'})

		// What is imported keeps the licence it came with: tools/smoke is
		// Rattle's, under Apache-2.0 alone, and is not ours to relicense. Its
		// first line names whom it is copyrighted by and its second the
		// licence, and both stay as they are.
		want := ours
		if strings.HasPrefix(p, "tools/smoke/") {
			want = upstream
			second, _, _ := bytes.Cut(rest(src), []byte{'\n'})
			if commented(first, leader, upstream) || commented(second, leader, upstream) {
				continue
			}
		} else if commented(first, leader, want) {
			continue
		}

		// The generated Unicode tables carry a third, honest header: the data
		// is Unicode's under its own licence, and the generated Rust around it
		// is ours — `(Apache-2.0 OR MIT) AND Unicode-3.0` says both, and the
		// AND is the Unicode licence's requirement, not a preference. Their
		// origin is `NOTICE.md`, and the files say `Do not edit`.
		if strings.Contains(string(first), "SPDX-License-Identifier:") && strings.Contains(string(first), "Unicode-3.0") {
			continue
		}
		out = append(out, Finding{Path: p, Line: 1, Rule: "licensing", Msg: fmt.Sprintf("does not start with a comment saying `%s`", want)})
	}

	// The licence boundary is the isolation boundary (F's RFC 0003): nothing of
	// the permissive tree names a path into third_party/. Read from strings,
	// where a path lives, and not from comments.
	for _, p := range t.files {
		if !SourceKinds[Ext(p)] && Ext(p) != ".bazel" && Ext(p) != ".bzl" {
			continue
		}
		if Top(p) == "third_party" || strings.HasPrefix(p, "tools/") {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		code, _ := t.noComments(p)
		for _, m := range anImport.FindAllIndex(code, -1) {
			out = append(out, at(t, "licensing", p, src, m[0], "the permissive tree does not name third_party/. Imported code is reachable only over a ring (LICENSING.md, F's RFC 0003)"))
		}
	}
	return out, nil
}

// rest is what follows a view's first line.
func rest(src []byte) []byte {
	if i := bytes.IndexByte(src, '\n'); i >= 0 {
		return src[i+1:]
	}
	return nil
}

// ---- lint-boundary ----------------------------------------------------------

const licencesFile = "tools/policy/licences.toml"

type licenceRow struct {
	Path    string `toml:"path"`
	Licence string `toml:"licence"`
	Reason  string `toml:"reason"`
}

type licenceFile struct {
	Package []licenceRow `toml:"package"`
}

// attrsOf an attribute's list, as the quoted targets inside it. The build's own
// dependency graph is what a BUILD file declares — this reads the declaration,
// and not a second opinion re-derived from the sources (RFC 0002).
var attrList = regexp.MustCompile(`\b(deps|test_deps)\s*=\s*\[([^\]]*)\]`)

// notOurs reads the licence registry: the packages whose licence is not ours,
// by whole package or by prefix, as trusted.bzl's packages are read.
func notOurs(t *Tree) ([]string, error) {
	data, err := t.Read(licencesFile)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", licencesFile, err)
	}
	var file licenceFile
	if err := toml.Unmarshal(data, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", licencesFile, err)
	}
	rows := make([]string, 0, len(file.Package))
	for _, row := range file.Package {
		if row.Path == "" {
			return nil, fmt.Errorf("%s: a [[package]] row with no path holds nothing", licencesFile)
		}
		rows = append(rows, row.Path)
	}
	return rows, nil
}

// notOursPackage is whether a package is under a licence that is not ours.
func notOursPackage(rows []string, pkg string) bool {
	for _, row := range rows {
		if pkg == row || strings.HasPrefix(pkg, row+"/") {
			return true
		}
	}
	return false
}

// boundary is the link half of the licence boundary: no crate of ours names a
// package whose licence is not ours in `deps` or `test_deps`. The path half —
// a source naming a path into an import — is lint-licensing's; the two are
// F's RFC 0003 kept, and the graph they are read from is Bazel's own.
func boundary(t *Tree) ([]Finding, error) {
	rows, err := notOurs(t)
	if err != nil {
		return nil, err
	}
	var out []Finding
	for _, p := range t.files {
		if filepath.Base(p) != "BUILD.bazel" && filepath.Base(p) != "BUILD" {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		pkg := path.Dir(p)
		for _, m := range attrList.FindAllSubmatchIndex(src, -1) {
			list := src[m[4]:m[5]]
			for _, q := range listed.FindAllSubmatchIndex(list, -1) {
				target := string(list[q[2]:q[3]])
				if !strings.HasPrefix(target, "//") {
					continue // `@rattle//` and friends are labels of another module
				}
				of := strings.SplitN(target[2:], ":", 2)[0]
				if notOursPackage(rows, of) && !notOursPackage(rows, pkg) {
					out = append(out, at(t, "boundary", p, src, m[0]+q[0],
						"names %s, whose licence is not ours. Imported code is reachable only over a ring, never by a link (LICENSING.md, F's RFC 0003)", target))
				}
			}
		}
	}
	return out, nil
}

// noComments is the view that keeps string literals.
func (t *Tree) noComments(p string) ([]byte, error) {
	data, err := t.Read(p)
	if err != nil {
		return nil, err
	}
	return syntax.NoComments(p, data), nil
}

// ---- lint-frame -------------------------------------------------------------

const trustedFile = "tools/policy/trusted.bzl"

var (
	asmFn      = regexp.MustCompile(`\basm\s+fn\b`)
	linkAttr   = regexp.MustCompile(`#\[link\s*\(`)
	foreignABI = regexp.MustCompile(`\bextern\s+"(C|system)[^"]*"`)
	listed     = regexp.MustCompile(`"([^"]+)"`)
	packages   = regexp.MustCompile(`packages\s*=\s*\[([^\]]*)\]`)
)

// trustedPackages reads the trusted base's list of packages from the file the
// build rules read, so the lint and the build can never disagree about it.
func trustedPackages(t *Tree) []string {
	src, err := t.Read(trustedFile)
	if err != nil {
		return nil
	}
	m := packages.FindSubmatch(src)
	if m == nil {
		return nil
	}
	var out []string
	for _, q := range listed.FindAllSubmatch(m[1], -1) {
		out = append(out, string(q[1]))
	}
	return out
}

// isTrusted says whether a source file is in the trusted base.
func isTrusted(base []string, p string) bool {
	pkg := "//" + path.Dir(p)
	for _, allowed := range base {
		if pkg == allowed || strings.HasPrefix(pkg, allowed+"/") {
			return true
		}
	}
	return false
}

func frame(t *Tree) ([]Finding, error) {
	base := trustedPackages(t)
	var out []Finding

	// Code in no layer is code no rule speaks to: the build cannot say what it
	// may depend on, because its directory does not say which kind it is.
	for _, p := range t.Stray() {
		out = append(out, Finding{Path: p, Rule: "frame", Msg: "is source in none of kernel/, user/ and host/. A crate stands in the layer it belongs to, because its directory is what says what it may depend on (RFC 0001)"})
	}
	for _, p := range t.Sources() {
		if isTrusted(base, p) {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		code, _ := t.Code(p)
		text, _ := t.noComments(p)
		for _, m := range asmFn.FindAllIndex(code, -1) {
			out = append(out, at(t, "frame", p, src, m[0], "an `asm fn` holds machine code no verdict covers outside the trusted base. Put it in a package %s lists, or widen the base by RFC", trustedFile))
		}
		for _, m := range linkAttr.FindAllIndex(code, -1) {
			out = append(out, at(t, "frame", p, src, m[0], "a link directive brings in foreign code, whose contract is an axiom"))
		}
		for _, m := range foreignABI.FindAllIndex(text, -1) {
			out = append(out, at(t, "frame", p, src, m[0], "a foreign interface is an axiom, and one false axiom voids every guarantee"))
		}
	}
	return out, nil
}

// ---- lint-percpu ------------------------------------------------------------

var (
	aStatic = regexp.MustCompile(`^\s*(?:pub(?:\([a-z]+\))?\s+)?static\s+(?:mut\s+)?[A-Za-z_][A-Za-z0-9_]*\s*:\s*(.+)$`)
	shared  = []string{"Atomic", "UnsafeCell", "Mutex", "RwLock", "RefCell", "Cell<"}
)

// percpuKeeps names the two files F names, where a static two cores reach is
// by design: the type that shards everything else, and the four words.
var percpuKeeps = map[string]string{
	"percpu": "the type that shards everything else",
	"smp":    "the four words two cores handshake through (F's RFC 0016)",
}

func percpu(t *Tree) ([]Finding, error) {
	var out []Finding
	for _, p := range t.WithExt("kernel/frame/src", ".rs", ".rt") {
		stem := path.Base(p)
		stem = stem[:strings.LastIndexByte(stem, '.')]
		if _, kept := percpuKeeps[stem]; kept {
			continue
		}
		code, err := t.Code(p)
		if err != nil {
			return nil, err
		}
		for n, line := range lines(code) {
			m := aStatic.FindSubmatch(line)
			if m == nil {
				continue
			}
			for _, kind := range shared {
				if bytes.Contains(m[1], []byte(kind)) {
					out = append(out, Finding{Path: p, Line: n, Rule: "percpu", Msg: fmt.Sprintf("a static of a kind two cores could reach (`%s`). Kernel state is per-CPU, behind PerCpu<T>; only percpu.rs and smp.rs hold a shared static, and a fifth word needs an argument (F's RFC 0016)", kind)})
					break
				}
			}
		}
	}
	return out, nil
}

// lines splits a view into its lines by number.
func lines(code []byte) map[int][]byte {
	out := map[int][]byte{}
	eachLine(code, func(n int, line []byte) { out[n] = line })
	return out
}

// ---- lint-mutations ---------------------------------------------------------

var (
	featureList = regexp.MustCompile(`crate_features\s*=\s*\[([^\]]*)\]`)
	aFeature    = regexp.MustCompile(`"([^"]*)"`)
)

func mutations(t *Tree) ([]Finding, error) {
	var out []Finding
	for _, p := range t.files {
		if Ext(p) != ".bazel" && Ext(p) != ".bzl" {
			continue
		}
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		text, _ := t.noComments(p)
		for _, m := range featureList.FindAllSubmatchIndex(text, -1) {
			for _, f := range aFeature.FindAllSubmatch(text[m[2]:m[3]], -1) {
				if strings.HasPrefix(string(f[1]), "mutate-") {
					out = append(out, at(t, "mutations", p, src, m[0], "the deliberate defect `%s` is on. A mutation is armed by a test that expects red, never by a build (F's RFC 0017)", f[1]))
				}
			}
		}
	}
	return out, nil
}

// ---- lint-paths -------------------------------------------------------------

// ustarName is the width of a name field in a ustar header, which `tar` uses
// for a path short enough to fit it. A release package is a tar.
const ustarName = 100

func paths(t *Tree) ([]Finding, error) {
	var out []Finding
	for _, p := range t.files {
		if len(p) > ustarName {
			out = append(out, Finding{Path: p, Rule: "paths", Msg: fmt.Sprintf("is %d bytes, and ustar's name field holds %d. Read here rather than in three red release jobs", len(p), ustarName)})
		}
	}
	return out, nil
}

// ---- lint-style -------------------------------------------------------------

func style(t *Tree) ([]Finding, error) {
	var out []Finding
	for _, p := range t.WithExt("tools", ".go") {
		src, err := t.Read(p)
		if err != nil {
			return nil, err
		}
		want, err := format.Source(src)
		if err != nil {
			out = append(out, Finding{Path: p, Line: 1, Rule: "style", Msg: "does not parse: " + err.Error()})
			continue
		}
		if !bytes.Equal(want, src) {
			out = append(out, Finding{Path: p, Line: 1, Rule: "style", Msg: "is not gofmt-clean; run gofmt -w"})
		}
	}
	return out, nil
}

// ---- lint-build-file --------------------------------------------------------

const lintBuildFile = "tools/rx/lint/BUILD.bazel"

func buildFile(t *Tree) ([]Finding, error) {
	have, err := t.Read(lintBuildFile)
	if err != nil {
		return []Finding{{Path: lintBuildFile, Rule: "build-file", Msg: "is missing; write it with `bazel run //tools/rx/cmd/rx -- lint -build-file -write`"}}, nil
	}
	if !bytes.Equal(bytes.TrimRight(have, "\n"), bytes.TrimRight([]byte(LintBuildFile()), "\n")) {
		return []Finding{{Path: lintBuildFile, Rule: "build-file", Msg: "is not what the registry writes, so a check in it is not a test. Write it again with `bazel run //tools/rx/cmd/rx -- lint -build-file -write`"}}, nil
	}
	return nil, nil
}
