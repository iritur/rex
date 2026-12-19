// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package doctor says whether this machine can build rex, and names what it
// cannot. It holds `tools/toolchain/pin.toml` against what is actually installed:
// a pin nobody checks is a comment.
//
// It is a reader. Nothing here installs, downloads or builds; what it reports
// is what a person or `bootstrap.sh` has already done, and every row says what
// its absence blocks.
package doctor

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"syscall"

	"github.com/BurntSushi/toml"

	"example.invalid/rex/tools/rx/internal/base"
)

// State is how a row came out.
type State int

const (
	OK      State = iota // what the pin names is there
	Warn                 // something is there that is not what the pin names
	Missing              // nothing is there
	Info                 // nothing to compare against; reported for the person
)

func (s State) String() string {
	switch s {
	case OK:
		return "ok"
	case Warn:
		return "warn"
	case Missing:
		return "missing"
	}
	return "info"
}

// Row is one thing the machine has, or has not.
type Row struct {
	What   string
	Found  string
	Need   string
	Blocks string
	State  State
}

// Pin is `tools/toolchain/pin.toml`. The keys with an underscore are named
// here as they are there: a reader matches a key to a field by name alone, so
// `RamGiB` would not find `ram_gib`, and a need nobody reads says zero.
type Pin struct {
	Bazel    struct{ Version string }
	Bazelisk Tool
	Go       Tool
	Rattle   Rattle
	Rust     struct {
		Nightly    string
		MuslTarget string `toml:"musl_target"`
	}
	Machine struct{ Avx2 bool }
	QEMU    struct{ Package string }
}

// Tool is something downloaded by hand. A sum is whatever the file records:
// one for Bazelisk, a table per platform for Go. `rx doctor` reads versions
// and not sums; a sum is checked by the person who verifies a download.
type Tool struct {
	Version string
	URL     string `toml:"url"`
	SHA256  any    `toml:"sha256"`
}

// Rattle is the language's checkout and what building it takes.
type Rattle struct {
	Repository string
	Commit     string
	Path       string
	Compiler   string
	Needs      struct {
		RamGiB  int `toml:"ram_gib"`
		Cores   int
		DiskGiB int `toml:"disk_gib"`
		Time    string
	}
}

// LoadPin reads the pin file.
func LoadPin(src []byte) (Pin, error) {
	var pin Pin
	if err := toml.Unmarshal(src, &pin); err != nil {
		return pin, err
	}
	if pin.Bazel.Version == "" || pin.Rattle.Commit == "" || pin.Rattle.Path == "" {
		return pin, errors.New("tools/toolchain/pin.toml names no Bazel version, or no Rattle commit or path")
	}
	return pin, nil
}

// CompilerLock is `tools/toolchain/rattle.lock`: the compiler a machine built, by sum.
type CompilerLock struct {
	SHA256 string `toml:"sha256"`
	Commit string `toml:"commit"`
}

// Check reads the machine. rattle is the path of Rattle's Bazel module.
func Check(repo base.Repo, pin Pin) []Row {
	var rows []Row
	add := func(what, found, need, blocks string, state State) {
		rows = append(rows, Row{What: what, Found: found, Need: need, Blocks: blocks, State: state})
	}

	bazel := firstLine(run("bazel", "--version"))
	bazelOK := strings.HasSuffix(bazel, pin.Bazel.Version)
	need := "bazel " + pin.Bazel.Version
	blocks := "everything: every crate is built and proved by Bazel"
	switch {
	case bazel == "":
		add("Bazel", "not on PATH", need, blocks, Missing)
	case bazelOK && readTrim(repo.Path(".bazelversion")) == pin.Bazel.Version:
		add("Bazel", bazel, need, "", OK)
	default:
		add("Bazel", bazel+"; .bazelversion says "+readTrim(repo.Path(".bazelversion")), need, blocks+" and a build that disagrees with Rattle's", Warn)
	}

	// Rattle's checkout, by the commit the pin names.
	rattle := filepath.Clean(repo.Path(filepath.FromSlash(pin.Rattle.Path)))
	commit := runGit(rattle, "rev-parse", "HEAD")
	short := func(s string) string {
		if len(s) > 9 {
			return s[:9]
		}
		return s
	}
	switch {
	case readTrim(filepath.Join(rattle, "MODULE.bazel")) == "":
		add("Rattle", "no checkout at "+pin.Rattle.Path, pin.Rattle.Repository+" at "+short(pin.Rattle.Commit), blocks, Missing)
	default:
		state := OK
		if commit != pin.Rattle.Commit {
			state = Warn
		}
		add("Rattle", short(commit)+" at "+pin.Rattle.Path, short(pin.Rattle.Commit), blocks+" on a commit nobody read", state)
		add("Rattle's Bazel", readTrim(filepath.Join(rattle, ".bazelversion")), pin.Bazel.Version, blocks, equalOr(readTrim(filepath.Join(rattle, ".bazelversion")), pin.Bazel.Version, OK, Warn))

		// The compiler, once bootstrap.sh has run there.
		compiler := filepath.Join(rattle, filepath.FromSlash(pin.Rattle.Compiler))
		sum := fileSum(compiler)
		lock := CompilerLock{}
		if data, err := os.ReadFile(repo.Path("tools/toolchain/rattle.lock")); err == nil {
			toml.Unmarshal(data, &lock)
		}
		switch {
		case sum == "":
			add("Rattle compiler", "not built: no "+pin.Rattle.Compiler, "build/rattle, by bootstrap.sh", "every crate: nothing compiles or proves until it exists", Missing)
		case lock.SHA256 != "" && lock.SHA256 != sum:
			add("Rattle compiler", sum[:12], lock.SHA256[:12]+" (tools/toolchain/rattle.lock)", "every number and proof recorded against the locked compiler", Warn)
		default:
			add("Rattle compiler", sum[:12], "any; record it with `rx doctor --record`", "", OK)
		}

		// The model of the processor its proofs are about, beside it or named.
		model := os.Getenv("X86_MODEL")
		if model == "" {
			model = filepath.Join(filepath.Dir(rattle), "x86-model")
		}
		add("x86 model", model, "x86-model beside Rattle, or $X86_MODEL", "the logic every proof is checked against", existsOr(model, OK, Missing))
	}

	// AnTT, which is built with a nightly Rust nobody else uses.
	nightly := run("rustup", "run", pin.Rust.Nightly, "rustc", "--version")
	targets := run("rustup", "target", "list", "--installed", "--toolchain", pin.Rust.Nightly)
	anttBlocks := "AnTT, and so the compiler: bootstrap.sh's stage 0"
	switch {
	case nightly == "":
		add("Rust nightly", pin.Rust.Nightly+" is not installed", "rustup toolchain install "+pin.Rust.Nightly, anttBlocks, Missing)
	case !strings.Contains(targets, pin.Rust.MuslTarget):
		add("Rust nightly", nightly, "also "+pin.Rust.MuslTarget+", by `rustup target add` in antt/", anttBlocks, Missing)
	default:
		add("Rust nightly", nightly, pin.Rust.Nightly+" and its musl target", "", OK)
	}

	// The machine itself, against what Rattle's README says a build takes.
	avx2 := hasFlag("avx2")
	if pin.Machine.Avx2 {
		add("Processor", map[bool]string{true: "runs AVX2", false: "no AVX2"}[avx2], "x86-64-v3: the compiler's own requirement", "the compiler itself", boolState(avx2, Missing))
	}
	ram := memTotalGiB()
	needRam := fmt.Sprintf("%d GiB (Rattle's README); less has built it, on a machine with time", pin.Rattle.Needs.RamGiB)
	add("Memory", fmt.Sprintf("%d GiB", ram), needRam, "a bootstrap below the need risks dying in stage 2 or later; nothing else", atLeast(ram >= pin.Rattle.Needs.RamGiB, Warn))
	add("Cores", strconv.Itoa(runtime.NumCPU()), fmt.Sprintf("%d, for "+pin.Rattle.Needs.Time, pin.Rattle.Needs.Cores), "nothing; it takes longer", atLeast(runtime.NumCPU() >= pin.Rattle.Needs.Cores, Warn))
	free := freeGiB(repo.Root)
	add("Disk", fmt.Sprintf("%d GiB free", free), fmt.Sprintf("%d GiB", pin.Rattle.Needs.DiskGiB), "the first build of the logic and the library", atLeast(free >= pin.Rattle.Needs.DiskGiB, Warn))

	qemu := firstLine(run(pin.QEMU.Package, "--version"))
	add("QEMU", or(qemu, pin.QEMU.Package+" is not on PATH"), pin.QEMU.Package+", a program of the machine", "every boot test", nonEmpty(qemu, OK, Missing))
	cc := firstLine(run("cc", "--version"))
	add("C compiler", or(cc, "cc is not on PATH"), "gcc, which Rattle's build asks for", "the entry layer's assembly and the image's link", nonEmpty(cc, OK, Missing))
	add("Go", or(firstLine(run("go", "version")), "not on PATH"), "none: Bazel fetches its own, from go.mod", "nothing; only `go test` outside Bazel", Info)
	return rows
}

// Record writes the lock with the compiler this machine built.
func Record(repo base.Repo, pin Pin) (CompilerLock, error) {
	compiler := filepath.Join(repo.Path(filepath.FromSlash(pin.Rattle.Path)), filepath.FromSlash(pin.Rattle.Compiler))
	sum := fileSum(compiler)
	if sum == "" {
		return CompilerLock{}, errors.New("no compiler to record: run bootstrap.sh in Rattle's folder first")
	}
	lock := CompilerLock{SHA256: sum, Commit: pin.Rattle.Commit}
	text := fmt.Sprintf("# SPDX-License-Identifier: Apache-2.0 OR MIT\n\n# Written by `rx doctor --record`, never by hand: the compiler this project's\n# numbers and proofs were recorded against, by the sum of its bytes.\nsha256 = %q\ncommit = %q\n", sum, pin.Rattle.Commit)
	if err := os.WriteFile(repo.Path("tools/toolchain/rattle.lock"), []byte(text), 0o644); err != nil {
		return lock, err
	}
	return lock, nil
}

func run(name string, args ...string) string {
	out, err := exec.Command(name, args...).Output()
	if err != nil {
		return ""
	}
	return string(out)
}

func runGit(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

func firstLine(s string) string {
	s, _, _ = strings.Cut(s, "\n")
	return strings.TrimSpace(s)
}

func readTrim(p string) string {
	data, err := os.ReadFile(p)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(data))
}

func fileSum(p string) string {
	data, err := os.ReadFile(p)
	if err != nil || len(data) == 0 {
		return ""
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func or(s, other string) string {
	if s == "" {
		return other
	}
	return s
}

func equalOr(found, want string, ok, bad State) State {
	if found == want {
		return ok
	}
	return bad
}

func existsOr(p string, ok, bad State) State {
	if _, err := os.Stat(p); err == nil {
		return ok
	}
	return bad
}

func nonEmpty(s string, ok, bad State) State {
	if s != "" {
		return ok
	}
	return bad
}

func atLeast(is bool, bad State) State {
	if is {
		return OK
	}
	return bad
}

func boolState(is bool, bad State) State {
	if is {
		return OK
	}
	return bad
}

func hasFlag(flag string) bool {
	data, err := os.ReadFile("/proc/cpuinfo")
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		if value, ok := strings.CutPrefix(line, "flags"); ok && strings.Contains(value, ":") {
			for _, f := range strings.Fields(value) {
				if f == flag {
					return true
				}
			}
		}
	}
	return false
}

func memTotalGiB() int {
	data, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0
	}
	for line := range strings.Lines(string(data)) {
		if value, ok := strings.CutPrefix(line, "MemTotal:"); ok {
			kb, _ := strconv.Atoi(strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(value), "kB")))
			return kb / (1 << 20)
		}
	}
	return 0
}

func freeGiB(p string) int {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(p, &stat); err != nil {
		return 0
	}
	return int(uint64(stat.Bavail) * uint64(stat.Bsize) >> 30)
}
