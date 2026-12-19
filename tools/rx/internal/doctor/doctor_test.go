// SPDX-License-Identifier: Apache-2.0 OR MIT

package doctor

import "testing"

// A key with an underscore in the pin has to be read as what it says. The
// first version of this read `ram_gib` into a field named `RamGiB`, which a
// reader matches by name alone and does not, so the machine check told a
// 15 GiB laptop that it needed none.
func TestLoadPinReadsEveryKey(t *testing.T) {
	src := `
[bazel]
version = "9.3.1"

[bazelisk]
version = "1.31.0"
sha256 = "one-sum"
url = "https://example.invalid/{version}/{os}-{arch}"

[go]
version = "1.27.5"

[go.sha256]
linux-amd64 = "another-sum"

[rattle]
repository = "example.invalid/rattle"
commit = "0123456789abcdef"
path = "../rattle/rattle"
compiler = "build/rattle"

[rattle.needs]
ram_gib = 32
cores = 12
disk_gib = 10
time = "four to six hours"

[rust]
nightly = "nightly-2026-08-15"
musl_target = "x86_64-unknown-linux-musl"

[machine]
avx2 = true

[qemu]
package = "qemu-system-x86_64"
`
	pin, err := LoadPin([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if pin.Rattle.Needs.RamGiB != 32 || pin.Rattle.Needs.DiskGiB != 10 || pin.Rattle.Needs.Cores != 12 {
		t.Fatalf("the needs were read as %d GiB, %d cores, %d GiB; the pin says 32, 12, 10", pin.Rattle.Needs.RamGiB, pin.Rattle.Needs.Cores, pin.Rattle.Needs.DiskGiB)
	}
	if pin.Rust.MuslTarget != "x86_64-unknown-linux-musl" {
		t.Fatalf("the musl target was read as %q", pin.Rust.MuslTarget)
	}
	if pin.Bazelisk.Version != "1.31.0" || pin.Bazel.Version != "9.3.1" || pin.Go.Version != "1.27.5" || pin.Rattle.Compiler != "build/rattle" {
		t.Fatalf("a version was not read: %+v", pin)
	}
	// A sum is one value for Bazelisk and a table for Go, and both parse.
	if sum, ok := pin.Bazelisk.SHA256.(string); !ok || sum != "one-sum" {
		t.Fatalf("Bazelisk's sum was read as %#v", pin.Bazelisk.SHA256)
	}
	if table, ok := pin.Go.SHA256.(map[string]any); !ok || table["linux-amd64"] != "another-sum" {
		t.Fatalf("Go's sums were read as %#v", pin.Go.SHA256)
	}
}

func TestLoadPinRefusesAnEmptyPin(t *testing.T) {
	if _, err := LoadPin([]byte("[bazel]\nversion = \"9.3.1\"\n")); err == nil {
		t.Fatal("a pin with no Rattle commit was accepted")
	}
	if _, err := LoadPin([]byte("not = [toml")); err == nil {
		t.Fatal("a file that is not TOML was accepted")
	}
}
