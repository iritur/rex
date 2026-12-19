// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// These reach the disk for F's tree. A test replaces them to hold F in
// memory, so that nothing it does is written anywhere.
var (
	walkDir  = filepath.WalkDir
	readFile = os.ReadFile
)

type ImportFile struct {
	From   string // absolute path in F
	To     string // repository path in rex, e.g. "abi/src/lib.rs"
	Hash   string // hex SHA-256 of the F file
	Exists bool   // rex already has a file at To
	Same   bool   // and it is byte-identical
}

// PlanImport lists the files that would make `crate` (the rex directory, e.g.
// "abi") the twin of F's `fdir` (e.g. "abi"): every file under froot/fdir/src
// is copied to crate/src with the same relative name. Nothing is written.
// `exists` and `read` speak of rex, by repository path.
func PlanImport(froot, fdir, crate string, exists func(path string) bool, read func(path string) ([]byte, error)) ([]ImportFile, error) {
	// A twin is a directory inside the repository: a trailing slash is a slip,
	// and the root or anything above it is no place for one.
	given := crate
	crate = path.Clean(strings.Trim(crate, "/"))
	if crate == "." || crate == ".." || strings.HasPrefix(crate, "../") {
		return nil, fmt.Errorf("%q is no directory for a twin", given)
	}
	froot, err := filepath.Abs(froot)
	if err != nil {
		return nil, err
	}
	src := filepath.ToSlash(filepath.Join(fdir, "src"))
	var plan []ImportFile
	err = walkFiles(froot, src, func(file string) error {
		data, err := readFile(filepath.Join(froot, file))
		if err != nil {
			return err
		}
		f := ImportFile{
			From: filepath.Join(froot, file),
			To:   path.Join(crate, "src", strings.TrimPrefix(file, src+"/")),
		}
		sum := sha256.Sum256(data)
		f.Hash = hex.EncodeToString(sum[:])
		if f.Exists = exists(f.To); f.Exists {
			twin, err := read(f.To)
			if err != nil {
				return err
			}
			f.Same = bytes.Equal(data, twin)
		}
		plan = append(plan, f)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", src, err)
	}
	return plan, nil
}

// ApplyImport writes a plan's files where they are missing. It never
// overwrites a file that differs (report those in the returned slice). A file
// the plan finds identical is left alone and not reported. The plan's word on
// what exists is trusted, so make the plan right before applying it.
//
// adjust, when not nil, is applied to a file's bytes before it is written:
// the dialect adjustment, so that what lands is the dialect's Rust and not
// F's verbatim. Only new files are adjusted; a file kept because it differs
// from F is a port in progress and is never touched.
func ApplyImport(plan []ImportFile, mkdirAll func(dir string) error, writeFile func(path string, data []byte) error) (skipped []ImportFile, err error) {
	return applyImport(plan, mkdirAll, writeFile, nil)
}

// ApplyImportAdjusted is ApplyImport with the adjustment made explicit, for
// the dialect: adjust, when not nil, is applied to a file's bytes before it
// is written, so that what lands is the dialect's Rust and not F's verbatim.
// Only new files are adjusted; a file kept because it differs from F is a
// port in progress and is never touched.
func ApplyImportAdjusted(plan []ImportFile, mkdirAll func(dir string) error, writeFile func(path string, data []byte) error, adjust func([]byte) []byte) (skipped []ImportFile, err error) {
	return applyImport(plan, mkdirAll, writeFile, adjust)
}

// applyImport is the body both entry points share.
func applyImport(plan []ImportFile, mkdirAll func(dir string) error, writeFile func(path string, data []byte) error, adjust func([]byte) []byte) (skipped []ImportFile, err error) {
	for _, f := range plan {
		switch {
		case f.Same:
		case f.Exists:
			skipped = append(skipped, f)
		default:
			data, err := readFile(f.From)
			if err != nil {
				return skipped, err
			}
			if adjust != nil {
				data = adjust(data)
			}
			if err := mkdirAll(path.Dir(f.To)); err != nil {
				return skipped, err
			}
			if err := writeFile(f.To, data); err != nil {
				return skipped, err
			}
		}
	}
	return skipped, nil
}

// Drift says, for files a plan says rex already has, which differ from F.
func Drift(plan []ImportFile) []ImportFile {
	var out []ImportFile
	for _, f := range plan {
		if f.Exists && !f.Same {
			out = append(out, f)
		}
	}
	return out
}
