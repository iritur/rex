// SPDX-License-Identifier: Apache-2.0 OR MIT

// Package base holds what every command needs: where the repository is, and
// how its tree is walked.
package base

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Repo is a checkout of rex. Root is absolute; every path this package hands
// out is relative to it and uses forward slashes.
type Repo struct {
	Root string
}

// ErrNoRepo says that no checkout was found above the starting directory.
var ErrNoRepo = errors.New("no rex checkout found: no MODULE.bazel naming rex above this directory, and neither REX_ROOT nor BUILD_WORKSPACE_DIRECTORY is set")

// ErrNoRoot says that a directory a command was told to read is not a checkout.
var ErrNoRoot = errors.New("the directory given is not a rex checkout: it holds no MODULE.bazel naming rex")

// Locate returns the checkout a command reads, in the order a command finds
// one: the directory it was told (flag), then REX_ROOT, then the directory
// `bazel run` names, then the directory the command stands in.
//
// A whole-tree check cannot be fed through Bazel's runfiles: a `glob` does not
// cross a package boundary and every crate is a package, so a check handed
// `glob(["**"])` from the root would see no crate at all, and pass. So such a
// check reads the checkout itself, and a test that runs one says where it is
// with REX_ROOT. Failing to find one is an error and never an empty pass.
func Locate(flag string) (Repo, error) {
	if flag != "" {
		return at(flag)
	}
	if dir := os.Getenv("REX_ROOT"); dir != "" {
		return at(dir)
	}
	if dir := os.Getenv("BUILD_WORKSPACE_DIRECTORY"); dir != "" {
		if repo, err := at(dir); err == nil {
			return repo, nil
		}
	}
	if dir := runfilesRoot(); dir != "" {
		return Repo{Root: dir}, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return Repo{}, err
	}
	return FindRoot(cwd)
}

// runfilesRoot finds the checkout through the runfiles of a test. `bazel test`
// stands a test in its runfiles, under the output tree and not under the
// checkout, so walking up from there finds nothing. But the one file a
// whole-tree test asks for by name, this repository's MODULE.bazel, is there
// as a link to the real file: following it names the checkout, with nothing
// configured and nothing passed on the command line.
func runfilesRoot() string {
	src := os.Getenv("TEST_SRCDIR")
	if src == "" {
		return ""
	}
	links, err := filepath.Glob(filepath.Join(src, "*", "MODULE.bazel"))
	if err != nil {
		return ""
	}
	for _, link := range links {
		real, err := filepath.EvalSymlinks(link)
		if err != nil {
			continue
		}
		if dir := filepath.Dir(real); isRoot(dir) {
			return dir
		}
	}
	return ""
}

func at(dir string) (Repo, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Repo{}, err
	}
	if !isRoot(abs) {
		return Repo{}, ErrNoRoot
	}
	return Repo{Root: abs}, nil
}

// FindRoot returns the checkout that holds start, or ErrNoRepo.
func FindRoot(start string) (Repo, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return Repo{}, err
	}
	for {
		if isRoot(dir) {
			return Repo{Root: dir}, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return Repo{}, ErrNoRepo
		}
		dir = parent
	}
}

func isRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "MODULE.bazel"))
	if err != nil {
		return false
	}
	for line := range strings.Lines(string(data)) {
		if strings.HasPrefix(line, "module(") && strings.Contains(line, `name = "rex"`) {
			return true
		}
	}
	return false
}

// Path joins a path relative to the repository root.
func (r Repo) Path(parts ...string) string {
	return filepath.Join(append([]string{r.Root}, parts...)...)
}

// Rel turns an absolute path inside the repository into a repository path.
// A path outside the repository is returned unchanged, absolute.
func (r Repo) Rel(p string) string {
	rel, err := filepath.Rel(r.Root, p)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return p
	}
	return filepath.ToSlash(rel)
}

// skipped names a directory no check reads. There is one list, on purpose:
// F wrote five directory walkers and four of them forgot a directory, and the
// ones that forgot `.claude` reported their findings against four other
// checkouts (F, CLAUDE.md, "Common mistakes").
var skipped = map[string]bool{
	".git":         true,
	".hg":          true,
	".svn":         true,
	"build":        true,
	".tools":       true,
	"target":       true,
	"node_modules": true,
}

// Skip says whether a directory of this name is never entered.
func Skip(name string) bool {
	return skipped[name] || strings.HasPrefix(name, "bazel-")
}

// Walk calls fn for every file below under, depth first, in lexical order.
// under is a repository path ("" is the root).
//
// A symbolic link is followed, because a checkout may be reached through one
// and a file Bazel hands a program is one; a cycle is not, since a directory
// is entered once by the path it really is. A file is always named by the path
// it was reached by. The error fn returns ends the walk, and so does any
// error other than a file vanishing mid-walk.
func (r Repo) Walk(under string, fn func(p string) error) error {
	return r.walk(r.Path(under), under, fn, map[string]bool{}, false)
}

// walk reads real, naming what it finds below prefix. A directory reached
// through a link is entered once by the path it really is, which is what ends
// a cycle; a directory reached directly is always entered, since without a
// link there is no cycle to close.
func (r Repo) walk(real, prefix string, fn func(p string) error, seen map[string]bool, linked bool) error {
	if linked {
		if seen[real] {
			return nil
		}
		seen[real] = true
	}
	entries, err := os.ReadDir(real)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return err
	}
	name := func(e fs.DirEntry) string {
		if prefix == "" {
			return e.Name()
		}
		return prefix + "/" + e.Name()
	}
	for _, e := range entries {
		rel := name(e)
		if e.Type()&fs.ModeSymlink != 0 {
			info, err := os.Stat(filepath.Join(real, e.Name()))
			if err != nil {
				continue
			}
			if info.IsDir() {
				if !Skip(e.Name()) {
					target, _ := filepath.EvalSymlinks(filepath.Join(real, e.Name()))
					if err := r.walk(target, rel, fn, seen, true); err != nil {
						return err
					}
				}
			} else if info.Mode().IsRegular() {
				if err := fn(rel); err != nil {
					return err
				}
			}
			continue
		}
		if e.IsDir() {
			if !Skip(e.Name()) {
				if err := r.walk(filepath.Join(real, e.Name()), rel, fn, seen, false); err != nil {
					return err
				}
			}
			continue
		}
		if e.Type().IsRegular() {
			if err := fn(rel); err != nil {
				return err
			}
		}
	}
	return nil
}

// Files returns every file below under whose name ends with one of exts, or
// every file when none are given.
func (r Repo) Files(under string, exts ...string) ([]string, error) {
	var out []string
	err := r.Walk(under, func(p string) error {
		if len(exts) == 0 || hasExt(p, exts) {
			out = append(out, p)
		}
		return nil
	})
	return out, err
}

func hasExt(p string, exts []string) bool {
	for _, ext := range exts {
		if strings.HasSuffix(p, ext) {
			return true
		}
	}
	return false
}

// Read reads a repository path.
func (r Repo) Read(p string) ([]byte, error) {
	return os.ReadFile(r.Path(p))
}

// Home returns the directory where `rx` keeps what it fetches outside the
// tree: $REX_HOME, or ~/.cache/rex. It is created if absent.
func Home() (string, error) {
	if dir := os.Getenv("REX_HOME"); dir != "" {
		return dir, os.MkdirAll(dir, 0o755)
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(cache, "rex")
	return dir, os.MkdirAll(dir, 0o755)
}

// Gibibytes formats a byte count for a person.
func Gibibytes(n uint64) string {
	return fmt.Sprintf("%.1f GiB", float64(n)/(1<<30))
}
