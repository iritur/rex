// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

// holdF keeps a tree of F in memory for one test: the package reads that tree
// and no disk until the test ends.
func holdF(t *testing.T, files map[string]string) {
	t.Helper()
	tree := fstest.MapFS{}
	for name, text := range files {
		tree[name] = &fstest.MapFile{Data: []byte(text)}
	}
	oldWalk, oldRead := walkDir, readFile
	walkDir = func(root string, fn fs.WalkDirFunc) error {
		return fs.WalkDir(tree, strings.TrimPrefix(root, "/"), func(p string, d fs.DirEntry, err error) error {
			return fn("/"+p, d, err)
		})
	}
	readFile = func(name string) ([]byte, error) {
		return fs.ReadFile(tree, strings.TrimPrefix(name, "/"))
	}
	t.Cleanup(func() { walkDir, readFile = oldWalk, oldRead })
}

// memory is rex for one test: what it has, and what was made or written in it.
type memory struct {
	files     map[string][]byte
	dirs      []string
	writes    []string
	cannot    map[string]bool // files `read` refuses
	failMkdir bool
	failWrite bool
}

func (m *memory) exists(path string) bool {
	_, ok := m.files[path]
	return ok
}

func (m *memory) read(path string) ([]byte, error) {
	if m.cannot[path] {
		return nil, fs.ErrPermission
	}
	data, ok := m.files[path]
	if !ok {
		return nil, fs.ErrNotExist
	}
	return data, nil
}

func (m *memory) mkdirAll(dir string) error {
	if m.failMkdir {
		return errors.New("no directory can be made")
	}
	m.dirs = append(m.dirs, dir)
	return nil
}

func (m *memory) write(path string, data []byte) error {
	if m.failWrite {
		return errors.New("no file can be written")
	}
	m.writes = append(m.writes, path)
	m.files[path] = slices.Clone(data)
	return nil
}

// fTree is F's crate `abi`, with a file outside src that a twin does not take.
var fTree = map[string]string{
	"f/abi/Cargo.toml":    "[package]\n",
	"f/abi/src/lib.rs":    "pub fn a() {}\n",
	"f/abi/src/door.rs":   "pub unsafe fn door() {}\n",
	"f/abi/src/deep/x.rs": "pub const X: u8 = 1;\n",
	"f/abi/tests/t.rs":    "// a test of F, not of its twin\n",
}

// rexHas is what rex holds of the twin before the plan: one file identical to
// F's and one that differs.
func rexHas() map[string][]byte {
	return map[string][]byte{
		"twin/src/lib.rs":  []byte("pub fn a() {}\n"),
		"twin/src/door.rs": []byte("something else\n"),
	}
}

func digest(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:])
}

func TestPlanImport(t *testing.T) {
	holdF(t, fTree)
	rex := &memory{files: rexHas()}
	plan, err := PlanImport("/f", "abi", "twin", rex.exists, rex.read)
	if err != nil {
		t.Fatal(err)
	}
	// Every file under src, in lexical order, and nothing else.
	want := []ImportFile{
		{From: "/f/abi/src/deep/x.rs", To: "twin/src/deep/x.rs", Hash: digest("pub const X: u8 = 1;\n")},
		{From: "/f/abi/src/door.rs", To: "twin/src/door.rs", Hash: digest("pub unsafe fn door() {}\n"), Exists: true},
		{From: "/f/abi/src/lib.rs", To: "twin/src/lib.rs", Hash: digest("pub fn a() {}\n"), Exists: true, Same: true},
	}
	if !slices.Equal(plan, want) {
		t.Errorf("plan is\n%+v\nwant\n%+v", plan, want)
	}
	for _, f := range plan {
		// The hash is of F's file, never of the one in rex that differs.
		if len(f.Hash) != 64 || strings.ToLower(f.Hash) != f.Hash {
			t.Errorf("%s has hash %q, want 64 lowercase hex digits", f.To, f.Hash)
		}
	}

	// A trailing slash on the twin's directory changes nothing.
	slashed, err := PlanImport("/f", "abi/", "twin/", rex.exists, rex.read)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(slashed, plan) {
		t.Errorf("a trailing slash moved the plan: %+v", slashed)
	}
}

func TestPlanImportFails(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
		crate string
		rex   *memory
	}{
		{
			name:  "F's crate has no src",
			files: map[string]string{"f/abi/Cargo.toml": "[package]\n"},
			crate: "twin",
			rex:   &memory{files: map[string][]byte{}},
		},
		{
			name:  "no rex directory for the twin",
			files: fTree,
			crate: "",
			rex:   &memory{files: map[string][]byte{}},
		},
		{
			name:  "the repository root is no twin",
			files: fTree,
			crate: "/",
			rex:   &memory{files: map[string][]byte{}},
		},
		{
			name:  "a twin above the repository",
			files: fTree,
			crate: "../elsewhere",
			rex:   &memory{files: map[string][]byte{}},
		},
		{
			name:  "rex has a file it will not let be read",
			files: fTree,
			crate: "twin",
			rex:   &memory{files: rexHas(), cannot: map[string]bool{"twin/src/lib.rs": true}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			holdF(t, c.files)
			plan, err := PlanImport("/f", "abi", c.crate, c.rex.exists, c.rex.read)
			if err == nil {
				t.Fatalf("PlanImport gave %+v and no error, want an error", plan)
			}
		})
	}

	// F's file itself may be gone between the plan and the walk.
	t.Run("F's file cannot be read", func(t *testing.T) {
		holdF(t, fTree)
		old := readFile
		readFile = func(name string) ([]byte, error) {
			if strings.HasSuffix(name, "door.rs") {
				return nil, fs.ErrPermission
			}
			return old(name)
		}
		t.Cleanup(func() { readFile = old })
		rex := &memory{files: map[string][]byte{}}
		if _, err := PlanImport("/f", "abi", "twin", rex.exists, rex.read); err == nil {
			t.Fatal("PlanImport said nothing about a file it could not read")
		}
	})
}

func TestApplyImport(t *testing.T) {
	holdF(t, fTree)
	rex := &memory{files: rexHas()}
	plan, err := PlanImport("/f", "abi", "twin", rex.exists, rex.read)
	if err != nil {
		t.Fatal(err)
	}
	skipped, err := ApplyImport(plan, rex.mkdirAll, rex.write)
	if err != nil {
		t.Fatal(err)
	}
	// The missing file is written under a directory that is made for it; the
	// identical one is left alone; the one that differs is reported and kept.
	if want := []string{"twin/src/deep"}; !slices.Equal(rex.dirs, want) {
		t.Errorf("directories made: %q, want %q", rex.dirs, want)
	}
	if want := []string{"twin/src/deep/x.rs"}; !slices.Equal(rex.writes, want) {
		t.Errorf("files written: %q, want %q", rex.writes, want)
	}
	if got := string(rex.files["twin/src/deep/x.rs"]); got != "pub const X: u8 = 1;\n" {
		t.Errorf("x.rs holds %q, want F's text", got)
	}
	if got := string(rex.files["twin/src/door.rs"]); got != "something else\n" {
		t.Errorf("door.rs was overwritten with %q", got)
	}
	if len(skipped) != 1 || skipped[0].To != "twin/src/door.rs" {
		t.Errorf("skipped %+v, want door.rs", skipped)
	}
}

func TestApplyImportFails(t *testing.T) {
	cases := []struct {
		name string
		rex  *memory
	}{
		{name: "no directory can be made", rex: &memory{files: map[string][]byte{}, failMkdir: true}},
		{name: "no file can be written", rex: &memory{files: map[string][]byte{}, failWrite: true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			holdF(t, fTree)
			plan, err := PlanImport("/f", "abi", "twin", c.rex.exists, c.rex.read)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := ApplyImport(plan, c.rex.mkdirAll, c.rex.write); err == nil {
				t.Fatal("ApplyImport said nothing, want an error")
			}
			if len(c.rex.writes) != 0 || len(c.rex.files) != 0 {
				t.Errorf("something was written all the same: %q", c.rex.writes)
			}
		})
	}

	t.Run("F's file is gone since the plan", func(t *testing.T) {
		holdF(t, fTree)
		rex := &memory{files: map[string][]byte{}}
		plan, err := PlanImport("/f", "abi", "twin", rex.exists, rex.read)
		if err != nil {
			t.Fatal(err)
		}
		readFile = func(string) ([]byte, error) { return nil, fs.ErrNotExist }
		skipped, err := ApplyImport(plan, rex.mkdirAll, rex.write)
		if err == nil {
			t.Fatal("ApplyImport wrote a plan whose F is gone, and said nothing")
		}
		if len(rex.writes) != 0 || skipped != nil {
			t.Errorf("wrote %q and skipped %+v before failing", rex.writes, skipped)
		}
	})
}

func TestDrift(t *testing.T) {
	holdF(t, fTree)
	rex := &memory{files: rexHas()}
	plan, err := PlanImport("/f", "abi", "twin", rex.exists, rex.read)
	if err != nil {
		t.Fatal(err)
	}
	// Only a file rex has and holds differently has drifted: a missing file
	// has not, nor has an identical one.
	got := Drift(plan)
	if len(got) != 1 || got[0].To != "twin/src/door.rs" {
		t.Errorf("drift is %+v, want door.rs", got)
	}
	none := &memory{files: map[string][]byte{"twin/src/lib.rs": []byte("pub fn a() {}\n")}}
	plan, err = PlanImport("/f", "abi", "twin", none.exists, none.read)
	if err != nil {
		t.Fatal(err)
	}
	if got := Drift(plan); got != nil {
		t.Errorf("drift is %+v where all is identical or missing, want none", got)
	}
}
