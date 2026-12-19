// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"reflect"
	"slices"
	"testing"
)

// Every construct of the table, once, in code. The hits are in file order; a
// line with two constructs has both.
const inCode = `#![no_std]
use core::arch::asm;
pub union Reg { word: u32, bytes: [u8; 4] }
#[repr(C, packed)]
struct Door(u16);
extern "system" fn shutdown() -> !;
#[link(name = "c")]
extern "C" {
    fn strlen(s: *const u8) -> usize;
}
static mut COUNTER: u32 = 0;
const _: () = assert!(core::mem::size_of::<Door>() == 2);
const BYTES: &[u8] = include_bytes!("table.bin");
fn ratio(x: f32) -> u32 { x as u32 }
use std::collections::HashMap;
unsafe { core::ptr::read_volatile(&COUNTER) };
global_asm!(".globl _start");
asm!("nop");
`

var inCodeHits = []Hit{
	{ConstructCoreArch, 2},
	{ConstructUnion, 3},
	{ConstructReprPacked, 4},
	{ConstructReprC, 4},
	{ConstructExternSystem, 6},
	{ConstructLink, 7},
	{ConstructExternC, 8},
	{ConstructStaticMut, 11},
	{ConstructLayoutAssert, 12},
	{ConstructIncludeBytes, 13},
	{ConstructFloat, 14},
	{ConstructUnorderedMap, 15},
	{ConstructUnsafe, 16},
	{ConstructVolatile, 16},
	{ConstructGlobalAsm, 17},
	{ConstructAsm, 18},
}

func TestScanRust(t *testing.T) {
	cases := []struct {
		name   string
		path   string // "k/src/lib.rs" when empty
		source string
		want   []Hit
	}{
		{name: "every construct once, in code", source: inCode, want: inCodeHits},
		{
			name:   "the same words in comments and strings are prose",
			source: inProse,
		},
		{
			name:   "an empty file",
			source: "",
		},
		{
			name:   "a path outside the Rust family scans to nothing",
			path:   "docs/notes.md",
			source: "unsafe { asm!(\"nop\") }",
		},
		{
			name:   "an attribute is not an unsafe block",
			source: "#[unsafe(no_mangle)]\npub extern \"C\" fn kmain(magic: u32) -> ! {\n    loop {}\n}\n",
			want:   []Hit{{ConstructExternC, 2}},
		},
		{
			name:   "lifetimes and characters are code",
			source: "pub fn f<'a>(x: &'a str) -> &'a str { let c = 'x'; let q = '\"'; unsafe { x } }\nfn g<'a>(r: &'a mut HashMap<u8, &'a str>, t: &'static mut u8) {}\n",
			want:   []Hit{{ConstructUnsafe, 1}, {ConstructUnorderedMap, 2}},
		},
		{
			name:   "unsafe_code is a lint, not unsafe",
			source: "#![deny(unsafe_code)]\n#[allow(unsafe_code)]\n#[unsafe(export_name = \"start\")]\nlet lint = undocumented_unsafe_blocks;\nunsafe fn f() {}\n",
			want:   []Hit{{ConstructUnsafe, 5}},
		},
		{
			name:   "the four keyword forms of unsafe",
			source: "unsafe impl Send for X {}\nunsafe trait T {}\nunsafe fn f() {}\nunsafe extern \"C\" { fn g(); }\n",
			want:   []Hit{{ConstructUnsafe, 1}, {ConstructUnsafe, 2}, {ConstructUnsafe, 3}, {ConstructUnsafe, 4}, {ConstructExternC, 4}},
		},
		{
			name: "repr(C) alone is repr(C) and not repr(packed)",
			source: "#[repr(C)]\nstruct A(u8);\n" +
				"#[repr(packed)]\nstruct B(u8);\n" +
				"#[repr(u8)]\nenum E {}\n" +
				"#[repr(C, align(8), packed(2))]\nstruct C(u16);\n",
			want: []Hit{{ConstructReprC, 1}, {ConstructReprPacked, 3}, {ConstructReprPacked, 7}, {ConstructReprC, 7}},
		},
		{
			// `extern "C" unsafe fn` is the older order of one unsafe function.
			name: "extern with a string literal, a block or a function",
			source: "extern crate alloc;\n" +
				"extern \"C\" {}\n" +
				"extern \"system\" fn wall();\n" +
				"extern \"C-unwind\" fn other();\n" +
				"extern \"C\" unsafe fn old();\n" +
				"unsafe extern \"C\" { pub fn raw(); }\n",
			want: []Hit{{ConstructExternC, 2}, {ConstructExternSystem, 3}, {ConstructExternC, 5}, {ConstructUnsafe, 5}, {ConstructUnsafe, 6}, {ConstructExternC, 6}},
		},
		{
			name:   "union only at item position",
			source: "mod m {\n    pub(crate) union U {\n        a: u32,\n    }\n}\nlet union = 1;\nfn h(union: u8) {}\n",
			want:   []Hit{{ConstructUnion, 2}},
		},
		{
			name:   "static mut, and a lifetime is not one",
			source: "static mut COUNT: u32 = 0;\npub static mut OTHER: u8 = 0;\nfn f(x: &'static mut u8) {}\nstatic CONST: u8 = 0;\n",
			want:   []Hit{{ConstructStaticMut, 1}, {ConstructStaticMut, 2}},
		},
		{
			name:   "volatile by name and in a path",
			source: "let a = p.read_volatile();\nlet b = core::ptr::read_volatile(p);\nunsafe { q.write_volatile(1) };\nlet c = ::volatile::read(p);\nlet d = volatile_read(p);\n",
			want:   []Hit{{ConstructVolatile, 1}, {ConstructVolatile, 2}, {ConstructUnsafe, 3}, {ConstructVolatile, 3}, {ConstructVolatile, 4}},
		},
		{
			name:   "assembly, and core::archive is not core::arch",
			source: "use core::arch::{asm, global_asm};\ncore::arch::asm!(\"nop\");\nunsafe { core::arch::global_asm!(\"x\") };\nlet s = core::archive::thing();\nfn asm_call() {}\n",
			want:   []Hit{{ConstructCoreArch, 1}, {ConstructCoreArch, 2}, {ConstructAsm, 2}, {ConstructUnsafe, 3}, {ConstructCoreArch, 3}, {ConstructGlobalAsm, 3}},
		},
		{
			name:   "include_bytes",
			source: "const T: &[u8] = include_bytes!(\"t.bin\");\nlet s = \"include_bytes!(\\\"t.bin\\\")\";\nfn include_bytes_of() {}\n",
			want:   []Hit{{ConstructIncludeBytes, 1}},
		},
		{
			name:   "a link attribute",
			source: "#[link(name = \"c\")]\nextern \"C\" {}\n#[derive(Clone)]\nstruct S;\n",
			want:   []Hit{{ConstructLink, 1}, {ConstructExternC, 2}},
		},
		{
			name:   "float and unordered map are whole words",
			source: "let a: f32 = 1.0f32; let b = 2.0f64; let c = F32::X;\nlet m: HashMap<u8, u8> = HashMap::new(); let s = HashSet::new(); let n = my_f32x4;\n",
			want:   []Hit{{ConstructFloat, 1}, {ConstructUnorderedMap, 2}, {ConstructUnorderedMap, 2}, {ConstructUnorderedMap, 2}},
		},
		{
			name:   "a layout assertion, across a line break too",
			source: "const _: () = assert!(size_of::<A>() == 1);\nconst _: () =\n    assert!(size_of::<B>() == 2);\nconst _: () = { assert!(size_of::<C>() == 4) };\nconst NAME: () = assert!(true);\n",
			want:   []Hit{{ConstructLayoutAssert, 1}, {ConstructLayoutAssert, 2}},
		},
		{
			name:   "raw and byte strings hold no code",
			source: "let r = r#\"unsafe { asm!(\"nop\") }\"#;\nlet b = b\"static mut X: extern \\\"C\\\" fn\";\nlet c = '\\n';\nunsafe {}\n",
			want:   []Hit{{ConstructUnsafe, 4}},
		},
		{
			name:   "line numbers are of the original source",
			source: "/* a comment\n   that spans\n   three lines */ fn a() {}\nlet s = \"a\n   b\";\nunsafe {}\n",
			want:   []Hit{{ConstructUnsafe, 6}},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			path := c.path
			if path == "" {
				path = "k/src/lib.rs"
			}
			got := ScanRust(path, []byte(c.source))
			if !slices.Equal(got, c.want) {
				t.Fatalf("ScanRust gave\n%v\nwant\n%v", got, c.want)
			}
			lines := lineCount([]byte(c.source))
			for _, h := range got {
				if h.Line < 1 || h.Line > lines {
					t.Errorf("hit %v is on no line of a %d-line file", h, lines)
				}
			}
		})
	}
}

// The words of inCode, each where a scanner must not look: a comment, a doc
// comment, a string, a raw string.
const inProse = `// use core::arch::asm;
/* pub union Reg { word: u32 } */
/// #[repr(C, packed)]
let one = "extern \"system\" fn shutdown();
#[link(name = \"c\")]
extern \"C\" { fn strlen(); }
static mut COUNTER: u32 = 0;";
let two = r#"const _: () = assert!(size_of::<Door>() == 2);
const BYTES: &[u8] = include_bytes!("table.bin");"#;
let three = "fn ratio(x: f32) -> u32 HashMap read_volatile global_asm! asm!";
`

func TestSummarize(t *testing.T) {
	cases := []struct {
		name  string
		hits  []Hit
		class Class
		count map[string]int
	}{
		{name: "no hits", class: Safe, count: map[string]int{}},
		{name: "unsafe is B", hits: []Hit{{ConstructUnsafe, 3}}, class: Unsafe, count: map[string]int{ConstructUnsafe: 1}},
		{name: "asm! is C", hits: []Hit{{ConstructAsm, 1}}, class: Privileged, count: map[string]int{ConstructAsm: 1}},
		{name: "global_asm! is C", hits: []Hit{{ConstructGlobalAsm, 1}}, class: Privileged},
		{name: "core::arch is C", hits: []Hit{{ConstructCoreArch, 1}}, class: Privileged},
		// The refused constructs are counted and do not make a crate harder.
		{name: "static mut alone stays A", hits: []Hit{{ConstructStaticMut, 1}, {ConstructUnion, 1}, {ConstructReprPacked, 1}, {ConstructLink, 1}}, class: Safe},
		{name: "unsafe under asm! stays C", hits: []Hit{{ConstructUnsafe, 1}, {ConstructAsm, 2}}, class: Privileged},
		{name: "two on one line are two", hits: []Hit{{ConstructUnsafe, 4}, {ConstructUnsafe, 4}}, class: Unsafe, count: map[string]int{ConstructUnsafe: 2}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := Summarize(c.hits, 12)
			if got.Class != c.class {
				t.Errorf("class %s, want %s", got.Class, c.class)
			}
			if got.Lines != 12 {
				t.Errorf("lines %d, want 12", got.Lines)
			}
			want := c.count
			if want == nil {
				want = map[string]int{}
				for _, h := range c.hits {
					want[h.Construct]++
				}
			}
			if got.Construct == nil || !reflect.DeepEqual(got.Construct, want) {
				t.Errorf("counts %v, want %v", got.Construct, want)
			}
		})
	}
}

func TestClass(t *testing.T) {
	cases := []struct {
		a, b, max Class
	}{
		{Safe, Safe, Safe},
		{Safe, Unsafe, Unsafe},
		{Unsafe, Safe, Unsafe},
		{Unsafe, Privileged, Privileged},
		{Privileged, Unsafe, Privileged},
		{Privileged, Privileged, Privileged},
	}
	for _, c := range cases {
		if got := Max(c.a, c.b); got != c.max {
			t.Errorf("Max(%s, %s) = %s, want %s", c.a, c.b, got, c.max)
		}
	}
	letters := map[Class]string{Safe: "A", Unsafe: "B", Privileged: "C"}
	for c, want := range letters {
		if got := c.String(); got != want {
			t.Errorf("class %d prints %q, want %q", c, got, want)
		}
	}
	// A value outside the three must not borrow a letter.
	if got := Class(9).String(); got == "A" || got == "B" || got == "C" || got == "" {
		t.Errorf("class 9 prints %q", got)
	}
}
