// SPDX-License-Identifier: Apache-2.0 OR MIT

package syntax

import (
	"strings"
	"testing"
)

// Every case is a source that holds words a scanner looks for, in places that
// are not code. Between ⟦ and ⟧ is what must be blanked; everything outside
// must come back byte for byte, and no position may move.
func TestCodeHidesProseAndKeepsCode(t *testing.T) {
	cases := []struct {
		name   string
		path   string
		marked string
	}{
		{
			name:   "rust comments",
			path:   "k/src/lib.rs",
			marked: "⟦// unsafe in a comment⟧\n⟦/* nested /* HashMap */ still */⟧ fn f() {}\n",
		},
		{
			name:   "rust strings and characters",
			path:   "k/src/lib.rs",
			marked: "let s = \"⟦static mut inside a string⟧\"; let c = '⟦x⟧'; let e = '⟦\\'⟧';\n",
		},
		{
			name:   "rust raw and byte strings",
			path:   "k/src/lib.rs",
			marked: "let a = r#\"⟦asm! here⟧\"#; let b = br\"⟦volatile⟧\"; let c = b\"⟦\\x41asm!⟧\"; let id = r#fn;",
		},
		{
			name:   "lifetimes and labels are code",
			path:   "k/src/lib.rs",
			marked: "fn f<'a>(x: &'a str) -> &'static str { 'outer: loop { break 'outer } }",
		},
		{
			name:   "rust escapes",
			path:   "k/src/lib.rs",
			marked: "let s = \"⟦a \\\" HashMap b⟧\"; let d = '⟦\\u{1F600}⟧'; let t = \"⟦é⟧\";",
		},
		{
			name:   "a string continued across a line keeps its newline",
			path:   "k/src/lib.rs",
			marked: "let s = \"⟦first \\\nsecond⟧\"; ⟦// tail⟧\n",
		},
		{
			name:   "an unterminated comment ends at the file",
			path:   "k/src/lib.rs",
			marked: "fn g() {}\n⟦/* never closed\n⟧",
		},
		{
			name:   "anttt comment",
			path:   "k/specs/Lib.antt",
			marked: "⟦-- unsafe is prose here⟧\nabbrev pub larger : ℕ → ℕ → ℕ\n",
		},
		{
			name:   "starlark comments, strings and docstrings",
			path:   "k/BUILD.bazel",
			marked: "⟦# proved = False⟧\nrattle_library( ⟦# unproved⟧\n    name = \"⟦x⟧\", ⟦# axioms⟧\n)  ⟦# proved = False⟧\n\"\"\"⟦proved = False\naxioms⟧\"\"\"\n",
		},
		{
			name:   "starlark raw string",
			path:   "k/bazel/rules.bzl",
			marked: "x = r\"⟦a\\b⟧\"  ⟦# c⟧\nd = \"⟦a#b⟧\"\n",
		},
		{
			name:   "toml comment",
			path:   "toolchain/pin.toml",
			marked: "version = \"1\" ⟦# proved = False⟧\n⟦# axioms⟧\n",
		},
		{
			name:   "a hash after a word is not a comment",
			path:   "x.sh",
			marked: "echo a#b ⟦# c⟧\n",
		},
		{
			name:   "other files are left alone",
			path:   "docs/x.md",
			marked: "unsafe /* not a comment */",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src, ranges := unmark(c.marked)
			got := string(Code(c.path, []byte(src)))
			if len(got) != len(src) {
				t.Fatalf("length moved: %d for %d", len(got), len(src))
			}
			inside := make([]bool, len(src))
			for _, r := range ranges {
				for i := r[0]; i < r[1]; i++ {
					inside[i] = true
					if got[i] != ' ' && got[i] != '\n' {
						t.Fatalf("byte %d (%q) inside a blanked region survived as %q", i, src[i], got[i])
					}
				}
			}
			for i := range src {
				if !inside[i] && got[i] != src[i] {
					t.Fatalf("byte %d changed outside a blanked region: %q became %q", i, src[i], got[i])
				}
			}
		})
	}
}

// unmark removes ⟦ and ⟧ and returns the ranges they enclosed, as offsets
// into the cleaned source.
func unmark(s string) (string, [][2]int) {
	var clean []byte
	var ranges [][2]int
	open := -1
	for i := 0; i < len(s); {
		r := s[i:]
		switch {
		case len(r) >= 3 && r[:3] == "⟦":
			open = len(clean)
			i += 3
		case len(r) >= 3 && r[:3] == "⟧":
			if open < 0 {
				panic("⟧ with no ⟦")
			}
			ranges = append(ranges, [2]int{open, len(clean)})
			open = -1
			i += 3
		default:
			clean = append(clean, s[i])
			i++
		}
	}
	return string(clean), ranges
}

func TestKindOf(t *testing.T) {
	cases := map[string]Kind{
		"abi/src/lib.rs":         Rust,
		"abi/src/lib.rt":         Rust,
		"abi/specs/Lib.antt":     AnTT,
		"abi/BUILD.bazel":        Starlark,
		"MODULE.bazel":           Starlark,
		"tools/bazel/rules.bzl":  Starlark,
		"claims/0001-x.toml":     TOML,
		"docker/entrypoint.sh":   Shell,
		"docker/Dockerfile":      Shell,
		"tools/rx/internal/x.go": Other,
	}
	for path, want := range cases {
		if got := KindOf(path); got != want {
			t.Errorf("KindOf(%q) = %v, want %v", path, got, want)
		}
	}
}

// NoComments blanks what is prose and leaves what a program holds in a string,
// which is where a path lives. A `//` or a `#` inside a string is not a comment.
func TestNoCommentsKeepsStringsAndSkipsThem(t *testing.T) {
	cases := []struct{ name, path, marked string }{
		{"rust", "k/src/lib.rs", "⟦// a comment with \"a string\"⟧\nlet p = \"third_party/x.rs\"; ⟦// https://not-a-comment⟧\n"},
		{"starlark", "k/BUILD.bazel", "deps = [\"//third_party/harfrust:x\"]  ⟦# a#b⟧\nurl = \"https://go.dev/dl\"  ⟦# tail⟧\n"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			src, ranges := unmark(c.marked)
			got := string(NoComments(c.path, []byte(src)))
			inside := make([]bool, len(src))
			for _, r := range ranges {
				for i := r[0]; i < r[1]; i++ {
					inside[i] = true
					if got[i] != ' ' && got[i] != '\n' {
						t.Fatalf("byte %d inside a comment survived as %q", i, got[i])
					}
				}
			}
			for i := range src {
				if !inside[i] && got[i] != src[i] {
					t.Fatalf("byte %d changed outside a comment: %q became %q", i, src[i], got[i])
				}
			}
			if !strings.Contains(got, "third_party/") {
				t.Fatalf("a path in a string was blanked: %q", got)
			}
		})
	}
}
