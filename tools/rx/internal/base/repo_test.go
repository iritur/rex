// SPDX-License-Identifier: Apache-2.0 OR MIT

package base

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func root(t *testing.T) Repo {
	t.Helper()
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "MODULE.bazel"), []byte("module(name = \"rex\")\n"), 0o644)
	repo, err := FindRoot(filepath.Join(dir, "a", "b"))
	if err != nil {
		t.Fatal(err)
	}
	return repo
}

func put(t *testing.T, repo Repo, p, text string) {
	t.Helper()
	full := repo.Path(p)
	os.MkdirAll(filepath.Dir(full), 0o755)
	if err := os.WriteFile(full, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The one list is the one every check gets: a build directory, a cache, a
// Bazel convenience link and a VCS directory are never read, and nothing else
// is skipped, because a directory a walker forgot is how F's walkers reported
// their findings against four other checkouts.
func TestWalkSkipsOnlyTheList(t *testing.T) {
	repo := root(t)
	put(t, repo, "abi/src/lib.rs", "")
	put(t, repo, ".claude/settings.json", "")
	put(t, repo, "kernel/.hidden", "")
	put(t, repo, "build/stage1/rattle", "")
	put(t, repo, ".tools/bin/x", "")
	put(t, repo, ".git/HEAD", "")
	os.Symlink(repo.Path("abi"), repo.Path("bazel-bin"))

	got, err := repo.Files("")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	want := []string{".claude/settings.json", "MODULE.bazel", "abi/src/lib.rs", "kernel/.hidden"}
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatalf("walked %v, want %v", got, want)
	}
}

func mustSymlink(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
}

// A file reached through a link is read, and a link that closes a cycle ends
// the branch instead of the walk.
func TestWalkFollowsFileLinksAndSurvivesACycle(t *testing.T) {
	repo := root(t)
	put(t, repo, "real/lib.rs", "x")
	put(t, repo, "abi/src/.keep", "")
	os.MkdirAll(repo.Path("loop"), 0o755)
	mustSymlink(t, repo.Path("real"), repo.Path("linked"))
	mustSymlink(t, repo.Path("loop"), repo.Path("loop/back"))
	mustSymlink(t, repo.Path("real/lib.rs"), repo.Path("abi/src/lib.rs"))

	got, _ := repo.Files("")
	sort.Strings(got)
	want := "MODULE.bazel abi/src/.keep abi/src/lib.rs linked/lib.rs real/lib.rs"
	if strings.Join(got, " ") != want {
		t.Fatalf("walked %v, want %v", got, want)
	}
}

func TestLocatePrefersWhatItIsTold(t *testing.T) {
	repo := root(t)
	empty := t.TempDir()
	t.Setenv("REX_ROOT", repo.Root)
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", empty)

	if got, err := Locate(""); err != nil || got.Root != repo.Root {
		t.Fatalf("Locate from REX_ROOT gave %v, %v", got.Root, err)
	}
	if _, err := Locate(empty); err == nil {
		t.Fatal("a directory with no MODULE.bazel was taken for a checkout")
	}
	t.Setenv("REX_ROOT", "")
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", "")
	t.Setenv("TEST_SRCDIR", "")
	t.Chdir(empty)
	if _, err := Locate(""); err == nil {
		t.Fatal("with nothing set and no checkout above, Locate found one")
	}
}

// A test Bazel runs stands in its runfiles, outside the checkout. The link to
// MODULE.bazel there is followed back to the checkout; a link to a file that is
// no checkout is not mistaken for one.
func TestLocateFollowsTheRunfilesLink(t *testing.T) {
	repo := root(t)
	t.Setenv("REX_ROOT", "")
	t.Setenv("BUILD_WORKSPACE_DIRECTORY", "")
	empty := t.TempDir()
	t.Chdir(empty)

	src := t.TempDir()
	os.MkdirAll(filepath.Join(src, "rex"), 0o755)
	os.MkdirAll(filepath.Join(src, "rattle"), 0o755)
	mustSymlink(t, repo.Path("MODULE.bazel"), filepath.Join(src, "rex", "MODULE.bazel"))
	other := filepath.Join(src, "other")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "MODULE.bazel"), []byte("module(name = \"rattle\")\n"), 0o644)
	t.Setenv("TEST_SRCDIR", src)

	got, err := Locate("")
	if err != nil || got.Root != repo.Root {
		t.Fatalf("Locate through runfiles gave %v, %v; want %v", got.Root, err, repo.Root)
	}

	os.Remove(filepath.Join(src, "rex", "MODULE.bazel"))
	if _, err := Locate(""); err == nil {
		t.Fatal("a runfiles tree with no checkout in it was taken for one")
	}
}
