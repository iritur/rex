// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"os"
	"strings"
	"testing"
)

func TestDialectAdjustRenamesFCrates(t *testing.T) {
	src := []byte("use f_abi::Layout;\nuse f_hash::Sha;\nuse f_virtio_blk::Queue;\n")
	got := string(DialectAdjust(src, map[string]string{
		"f_abi": "rx_abi", "f_hash": "rx_hash", "f_virtio_blk": "rx_virtio_blk",
	}))
	for _, want := range []string{"use rx_abi::Layout;", "use rx_hash::Sha;", "use rx_virtio_blk::Queue;"} {
		if !strings.Contains(got, want) {
			t.Errorf("the rename missed %q in:\n%s", want, got)
		}
	}
	if strings.Contains(got, "f_") {
		t.Errorf("an F crate name survived:\n%s", got)
	}
}

func TestDialectAdjustMovesAllocToStd(t *testing.T) {
	src := []byte("extern crate alloc;\n\nuse alloc::vec::Vec;\nuse alloc::collections::BTreeMap;\n")
	got := string(DialectAdjust(src, nil))
	if strings.Contains(got, "extern crate alloc") {
		t.Errorf("the extern line survived:\n%s", got)
	}
	for _, want := range []string{"use std::vec::Vec;", "use std::collections::BTreeMap;"} {
		if !strings.Contains(got, want) {
			t.Errorf("the alloc move missed %q in:\n%s", want, got)
		}
	}
}

func TestDialectAdjustImportsDebugAfterTheDocBlock(t *testing.T) {
	src := []byte("// SPDX-License-Identifier: Apache-2.0 OR MIT\n\n//! One derivation.\n//! More docs.\n\n#[derive(Clone, Debug)]\npub struct Seed;\n")
	got := string(DialectAdjust(src, nil))
	if !strings.Contains(got, "use std::fmt::Debug;") {
		t.Fatalf("no Debug import in:\n%s", got)
	}
	if !strings.Contains(got, "//! More docs.\n\nuse std::fmt::Debug;\n\n#[derive(Clone, Debug)]") {
		t.Errorf("the import is not between the docs and the first item:\n%s", got)
	}
}

func TestDialectAdjustLeavesTheImportedAlone(t *testing.T) {
	with := []byte("// SPDX-License-Identifier: Apache-2.0 OR MIT\n\nuse std::fmt::Debug;\n\n#[derive(Debug)]\npub struct S;\n")
	if got := string(DialectAdjust(with, nil)); got != string(with) {
		t.Errorf("a file that already imports Debug changed:\n%s", got)
	}
	without := []byte("// SPDX-License-Identifier: Apache-2.0 OR MIT\n\npub const X: u8 = 1;\n")
	if got := string(DialectAdjust(without, nil)); got != string(without) {
		t.Errorf("a file with no derive changed:\n%s", got)
	}
}

func TestApplyImportAdjustsNewFilesOnly(t *testing.T) {
	from := t.TempDir() + "/lib.rs"
	writeFile := func(p, s string) {
		t.Helper()
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(from, "use f_hash::Sha;\n")

	fresh := false
	plan := []ImportFile{
		{From: from, To: "kept.rs", Exists: true, Same: true},
		{From: from, To: "differs.rs", Exists: true},
		{From: from, To: "new.rs"},
	}
	var written []string
	_, err := ApplyImportAdjusted(plan,
		func(string) error { return nil },
		func(p string, data []byte) error {
			written = append(written, p+" :: "+string(data))
			if p == "new.rs" {
				fresh = strings.Contains(string(data), "rx_hash")
			}
			return nil
		},
		func(data []byte) []byte { return []byte(strings.ReplaceAll(string(data), "f_hash", "rx_hash")) })
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 1 || !strings.HasPrefix(written[0], "new.rs") {
		t.Errorf("a kept or differing file was written: %v", written)
	}
	if !fresh {
		t.Errorf("the new file was written unadjusted")
	}
}
