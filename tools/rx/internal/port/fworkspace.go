// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"

	"example.invalid/rex/tools/rx/internal/base"
	"example.invalid/rex/tools/rx/internal/syntax"
)

// FCrate is one member of F's workspace.
type FCrate struct {
	Name    string   // package name, e.g. "f-abi" (the `name` key, or derived from the directory when absent)
	Dir     string   // relative to F's root: "abi", "user/virtio-blk", "xtask"
	LOC     int      // lines in its src/**/*.rs
	Files   int      // number of those files
	Deps    []string // workspace crates it depends on, by directory ("abi", "env"), sorted, from its [dependencies] keys that start with "f-"
	NoStd   bool     // its lib.rs or main.rs has `#![no_std]`
	Unsafe  bool     // its Cargo.toml sets unsafe_code to "allow" (missing key or "forbid" is false)
	Summary Summary  // the scan of all its src/**/*.rs
}

// LoadF reads F's workspace: every member of the `members` list in
// root/Cargo.toml. root is F's checkout.
func LoadF(root string) ([]FCrate, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	manifest, err := loadManifest(filepath.Join(root, "Cargo.toml"))
	if err != nil {
		return nil, err
	}
	workspace := table(manifest, "workspace")
	members, err := membersOf(workspace)
	if err != nil {
		return nil, err
	}
	inherited := inherited{
		lints: table(workspace, "lints", "rust"),
		paths: table(workspace, "dependencies"),
	}
	crates := make([]FCrate, 0, len(members))
	for _, dir := range members {
		c, err := loadCrate(root, dir, inherited)
		if err != nil {
			return nil, err
		}
		crates = append(crates, c)
	}
	return crates, nil
}

// inherited is what the root's [workspace] holds for a member that takes it.
type inherited struct {
	lints map[string]any // [lints.rust]
	paths map[string]any // [dependencies], by crate name
}

// membersOf lists the members of a workspace. A glob names no directory of
// its own, so it is refused rather than looked for.
func membersOf(workspace map[string]any) ([]string, error) {
	if workspace == nil {
		return nil, errors.New("Cargo.toml has no [workspace] table")
	}
	list, ok := workspace["members"].([]any)
	if !ok {
		return nil, errors.New("[workspace] has no members list")
	}
	var out []string
	for _, member := range list {
		var dir string
		switch member := member.(type) {
		case string:
			dir = member
		case map[string]any:
			dir = str(member, "path")
		}
		if dir == "" || strings.ContainsAny(dir, `*?[]`) {
			return nil, fmt.Errorf("[workspace] member %v is not a directory", member)
		}
		out = append(out, path.Clean(dir))
	}
	return out, nil
}

func loadCrate(root, dir string, inherited inherited) (FCrate, error) {
	manifest, err := loadManifest(filepath.Join(root, dir, "Cargo.toml"))
	if err != nil {
		return FCrate{}, err
	}
	c := FCrate{
		Name:   str(table(manifest, "package"), "name"),
		Dir:    dir,
		Deps:   dependencies(manifest, inherited.paths),
		Unsafe: allowsUnsafe(manifest, inherited.lints),
	}
	if c.Name == "" {
		c.Name = path.Base(dir)
	}
	src := dir + "/src"
	summary := Summary{Construct: map[string]int{}, Class: Safe}
	err = walkFiles(root, src, func(file string) error {
		if !strings.HasSuffix(file, ".rs") {
			return nil
		}
		data, err := readFile(filepath.Join(root, file))
		if err != nil {
			return err
		}
		one := Summarize(ScanRust(file, data), lineCount(data))
		for k, n := range one.Construct {
			summary.Construct[k] += n
		}
		summary.Class = Max(summary.Class, one.Class)
		summary.Lines += one.Lines
		c.Files++
		if path.Dir(file) == src && hasNoStd(file, data) {
			c.NoStd = true
		}
		return nil
	})
	if err != nil {
		return FCrate{}, fmt.Errorf("%s: %w", src, err)
	}
	c.LOC = summary.Lines
	c.Summary = summary
	return c, nil
}

// dependencies lists the workspace crates a manifest depends on, by directory.
// The root's [workspace.dependencies] gives the directory, because not every
// twin is a top-level crate: `f-assembler` is "user/assembler".
func dependencies(manifest, workspaceDeps map[string]any) []string {
	var out []string
	for name := range table(manifest, "dependencies") {
		dir, ok := strings.CutPrefix(name, "f-")
		if !ok || dir == "" {
			continue
		}
		if p := str(table(workspaceDeps, name), "path"); p != "" {
			dir = path.Clean(p)
		}
		out = append(out, dir)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// allowsUnsafe says whether a crate's lints let `unsafe` be written. A crate
// that inherits the workspace's lints takes the root's answer where its own
// [lints.rust] has none.
func allowsUnsafe(manifest, workspaceLints map[string]any) bool {
	lints := table(manifest, "lints")
	level := str(table(lints, "rust"), "unsafe_code")
	if inherits, _ := lints["workspace"].(bool); level == "" && inherits {
		level = str(workspaceLints, "unsafe_code")
	}
	return level == "allow"
}

// hasNoStd says whether a crate root has `#![no_std]` in code. F's prose says
// it in a comment more often than its code does.
func hasNoStd(file string, src []byte) bool {
	code := syntax.Code(file, src)
	for i, c := range code {
		if c == '#' {
			if _, ok := match(code, i+1, "!", "[", "no_std", "]"); ok {
				return true
			}
		}
	}
	return false
}

// loadManifest decodes a Cargo.toml into its tables.
func loadManifest(file string) (map[string]any, error) {
	data, err := readFile(file)
	if err != nil {
		return nil, err
	}
	var m map[string]any
	if err := toml.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	return m, nil
}

// table returns the table at a path of keys, or nil when a key is missing or
// does not hold a table.
func table(m map[string]any, keys ...string) map[string]any {
	for _, k := range keys {
		next, _ := m[k].(map[string]any)
		if next == nil {
			return nil
		}
		m = next
	}
	return m
}

// str returns the string at a key, or "" when the key is missing or does not
// hold one.
func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

// walkFiles calls fn with every regular file below root/dir, depth first and
// in lexical order, by its path from root with forward slashes. It follows no
// symbolic link, since a link is how one checkout reads another.
func walkFiles(root, dir string, fn func(file string) error) error {
	start := filepath.Join(root, dir)
	return walkDir(start, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if p != start && base.Skip(d.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		return fn(filepath.ToSlash(rel))
	})
}

// lineCount returns the number of lines in a file: its newlines, and one more
// when the last line has none.
func lineCount(src []byte) int {
	n := bytes.Count(src, []byte{'\n'})
	if len(src) > 0 && src[len(src)-1] != '\n' {
		n++
	}
	return n
}
