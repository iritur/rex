// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fakeF is a workspace of three members: alpha inherits the workspace's lints
// and is safe, beta overrides them and writes `unsafe`, and gamma has no
// `name` of its own and holds `asm!`.
var fakeF = map[string]string{
	"Cargo.toml": `
[workspace]
members = ["alpha", "nested/beta", "gamma"]

[workspace.dependencies]
f-alpha = { path = "alpha" }
f-beta = { path = "nested/beta" }

[workspace.lints.rust]
unsafe_code = "forbid"
`,
	"alpha/Cargo.toml": `
[package]
name = "f-alpha"
version.workspace = true

[lints]
workspace = true
`,
	"alpha/src/lib.rs":   "#![no_std]\n//! prose that says unsafe, asm! and HashMap\n\npub fn add(a: u32, b: u32) -> u32 { a + b }\n",
	"alpha/src/inner.rs": "pub static X: u8 = 1;\n// static mut Y: u8 = 2;\n",
	"nested/beta/Cargo.toml": `
[package]
name = "f-beta"

[dependencies]
f-alpha.workspace = true
other = "1"

[lints.rust]
unsafe_code = "allow"
`,
	"nested/beta/src/lib.rs": "#![no_std]\npub unsafe fn peek(p: *const u8) -> u8 {\n    unsafe { core::ptr::read_volatile(p) }\n}\n",
	"gamma/Cargo.toml": `
[package]
version = "0.0.1"

[dependencies]
f-beta = { workspace = true }

[lints.rust]
unsafe_code = "warn"
`,
	"gamma/src/main.rs": "use core::arch::asm;\npub fn halt() {\n    unsafe { asm!(\"hlt\") };\n}\n",
}

// writeF writes a tree of files and returns the root it wrote them under.
func writeF(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, text := range files {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestLoadF(t *testing.T) {
	crates, err := LoadF(writeF(t, fakeF))
	if err != nil {
		t.Fatal(err)
	}
	if len(crates) != 3 {
		t.Fatalf("got %d members, want 3", len(crates))
	}
	alpha, beta, gamma := crates[0], crates[1], crates[2]
	if alpha.Name != "f-alpha" || alpha.Dir != "alpha" {
		t.Errorf("alpha is %q in %q", alpha.Name, alpha.Dir)
	}
	if alpha.LOC != 6 || alpha.Files != 2 {
		t.Errorf("alpha has %d lines in %d files, want 6 in 2", alpha.LOC, alpha.Files)
	}
	if !alpha.NoStd || alpha.Unsafe || alpha.Summary.Class != Safe {
		t.Errorf("alpha: no_std %v, unsafe allowed %v, class %s; want true, false, A", alpha.NoStd, alpha.Unsafe, alpha.Summary.Class)
	}
	if len(alpha.Deps) != 0 {
		t.Errorf("alpha depends on %v, want nothing", alpha.Deps)
	}
	if len(alpha.Summary.Construct) != 0 || alpha.Summary.Lines != 6 {
		t.Errorf("alpha scan is %v in %d lines, want nothing in 6", alpha.Summary.Construct, alpha.Summary.Lines)
	}

	if beta.Name != "f-beta" || beta.Dir != "nested/beta" {
		t.Errorf("beta is %q in %q", beta.Name, beta.Dir)
	}
	// A dependency written `f-alpha.workspace = true` is a table, not a line.
	if !reflect.DeepEqual(beta.Deps, []string{"alpha"}) {
		t.Errorf("beta depends on %v, want [alpha]", beta.Deps)
	}
	if !beta.NoStd || !beta.Unsafe || beta.Summary.Class != Unsafe {
		t.Errorf("beta: no_std %v, unsafe allowed %v, class %s; want true, true, B", beta.NoStd, beta.Unsafe, beta.Summary.Class)
	}
	if beta.Summary.Construct[ConstructUnsafe] != 2 || beta.Summary.Construct[ConstructVolatile] != 1 {
		t.Errorf("beta scan is %v, want unsafe 2 and volatile 1", beta.Summary.Construct)
	}

	// A manifest with no `name` goes by its directory, and `f-beta` is
	// "nested/beta" because the root's [workspace.dependencies] says so.
	if gamma.Name != "gamma" || gamma.Dir != "gamma" {
		t.Errorf("gamma is %q in %q", gamma.Name, gamma.Dir)
	}
	if !reflect.DeepEqual(gamma.Deps, []string{"nested/beta"}) {
		t.Errorf("gamma depends on %v, want [nested/beta]", gamma.Deps)
	}
	if gamma.NoStd || gamma.Unsafe {
		// `unsafe_code = "warn"` is not "allow".
		t.Errorf("gamma: no_std %v, unsafe allowed %v; want false, false", gamma.NoStd, gamma.Unsafe)
	}
	if gamma.Summary.Class != Privileged || gamma.Summary.Construct[ConstructAsm] != 1 || gamma.Summary.Construct[ConstructCoreArch] != 1 {
		t.Errorf("gamma is class %s with %v, want C with asm! 1 and core::arch 1", gamma.Summary.Class, gamma.Summary.Construct)
	}
}

func TestLoadFFails(t *testing.T) {
	cases := []struct {
		name  string
		files map[string]string
	}{
		{
			name:  "no root manifest",
			files: map[string]string{},
		},
		{
			name: "no [workspace] table",
			files: map[string]string{
				"Cargo.toml": "[package]\nname = \"lonely\"\n",
			},
		},
		{
			name: "no members list",
			files: map[string]string{
				"Cargo.toml": "[workspace]\nresolver = \"3\"\n",
			},
		},
		{
			name: "a member named by a glob",
			files: map[string]string{
				"Cargo.toml": "[workspace]\nmembers = [\"*\"]\n",
			},
		},
		{
			name: "a member that is not there",
			files: map[string]string{
				"Cargo.toml": "[workspace]\nmembers = [\"ghost\"]\n",
			},
		},
		{
			name: "a member with no src",
			files: map[string]string{
				"Cargo.toml":        "[workspace]\nmembers = [\"hollow\"]\n",
				"hollow/Cargo.toml": "[package]\nname = \"hollow\"\n",
			},
		},
		{
			name: "a manifest that is not TOML",
			files: map[string]string{
				"Cargo.toml":        "[workspace]\nmembers = [\"broken\"]\n",
				"broken/Cargo.toml": "[package]\nname = \n",
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			crates, err := LoadF(writeF(t, c.files))
			if err == nil {
				t.Fatalf("LoadF gave %d members and no error, want an error", len(crates))
			}
			if crates != nil {
				t.Errorf("LoadF returned crates with its error: %v", crates)
			}
		})
	}
}

// TestLoadFReal reads the survey's numbers off the real F rather than
// trusting them. F's `members` list has 28 entries, 17 at the root and 11
// under user/: the brief's 27 is one short of it.
func TestLoadFReal(t *testing.T) {
	const root = "/home/dimmus/f"
	if _, err := os.Stat(filepath.Join(root, "Cargo.toml")); err != nil {
		t.Skip("F is not checked out at " + root)
	}
	crates, err := LoadF(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(crates) != 28 {
		t.Errorf("got %d members, want 28", len(crates))
	}
	byDir := map[string]FCrate{}
	for _, c := range crates {
		byDir[c.Dir] = c
		t.Logf("%-18s %6d LOC %3d files  %s  unsafe-allowed=%-5v  %s",
			c.Dir, c.LOC, c.Files, c.Summary.Class, c.Unsafe, strings.Join(top(c.Summary, 3), " "))
	}
	for _, dir := range []string{"abi", "ring", "kernel"} {
		if c := byDir[dir]; !c.Unsafe {
			t.Errorf("%s does not allow unsafe, want allowed", dir)
		}
	}
	for _, c := range crates {
		switch c.Dir {
		case "abi", "ring", "kernel":
		default:
			if c.Unsafe {
				t.Errorf("%s allows unsafe; only abi, ring and kernel may", c.Dir)
			}
		}
	}
	if c := byDir["kernel"]; c.Summary.Class != Privileged {
		t.Errorf("kernel is class %s, want C", c.Summary.Class)
	}
	for _, dir := range []string{"env", "hash", "text", "user/init"} {
		if c := byDir[dir]; c.Summary.Class != Safe {
			t.Errorf("%s is class %s, want A", dir, c.Summary.Class)
		}
	}
	if c := byDir["xtask"]; c.LOC <= 45_000 {
		t.Errorf("xtask has %d lines, want more than 45,000", c.LOC)
	}
}
