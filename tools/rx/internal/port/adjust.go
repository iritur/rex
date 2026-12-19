// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"bytes"
	"regexp"
	"strings"
)

// A dialect adjustment is what F's Rust needs to be Rattle's dialect, applied
// to a file at import time, before it is written. Three things, each one the
// compiler taught us on the first crates:
//
//   - F's crate names in paths (`f_abi::Layout`) become rex's (`rx_abi::…`),
//     from the map: every row names its twin.
//   - F took `Vec` and `BTreeMap` from `alloc`, which is a crate name the
//     dialect does not have; there they are `std::`, and the
//     `extern crate alloc;` line is gone.
//   - A `Debug` derive needs the trait imported: `use std::fmt::Debug;`,
//     inserted after the file's licence line and doc block.
//
// Nothing else is touched. A file that already imports `Debug` is left alone;
// a file with no derives is left alone. Everything the adjustment does is
// visible in the diff, and `rx port status` reports the file as moved on from
// F, which is what a port in progress looks like.

var (
	allocLine   = regexp.MustCompile(`(?m)^extern crate alloc;\n`)
	allocPaths  = regexp.MustCompile(`\balloc::`)
	debugDerive = regexp.MustCompile(`derive\([^)]*\bDebug\b`)
	debugUse    = regexp.MustCompile(`(?m)^use std::fmt::Debug;`)
)

// firstItem is the first line of a file that is neither the licence, a doc
// comment, a blank, nor an inner attribute: where an import can stand.
var firstItem = regexp.MustCompile(`(?m)^(use |pub |fn |const |static |mod |#\[derive|#\[inline|#\[must_use|#\[repr|#\[cfg|#\[total|data )`)

// DialectAdjust returns src with the three adjustments above. replacements
// maps F's crate names to rex's; it may be nil.
func DialectAdjust(src []byte, replacements map[string]string) []byte {
	out := src
	for from, to := range replacements {
		out = bytes.ReplaceAll(out, []byte(from), []byte(to))
	}
	out = allocLine.ReplaceAll(out, nil)
	out = allocPaths.ReplaceAll(out, []byte("std::"))

	if debugDerive.Match(out) && !debugUse.Match(out) {
		if at := firstItem.FindIndex(out); at != nil {
			line := []byte("use std::fmt::Debug;\n\n")
			adjusted := make([]byte, 0, len(out)+len(line))
			adjusted = append(adjusted, out[:at[0]]...)
			adjusted = append(adjusted, line...)
			adjusted = append(adjusted, out[at[0]:]...)
			out = adjusted
		}
	}
	return out
}

// FCodeName is the name F's sources use for the crate of a directory: the
// directory with its dashes as underscores, behind F's `f_` prefix.
func FCodeName(dir string) string {
	return "f_" + strings.ReplaceAll(dir, "-", "_")
}
