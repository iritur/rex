// SPDX-License-Identifier: Apache-2.0 OR MIT

package rattle

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func TestZZSweep(t *testing.T) {
	roots := map[string]string{}
	if r, err := filepath.Abs(filepath.Join("..", "..", "..", "..", "..", "rattle", "rattle")); err == nil {
		roots["rattle"] = r
	}
	if r, err := filepath.Abs(filepath.Join("..", "..", "..", "..")); err == nil {
		roots["rex"] = r
	}
	for name, root := range roots {
		files, clauses, ghosts, internal, fns := 0, 0, 0, 0, 0
		var errs []string
		kinds := map[string]int{}
		start := time.Now()
		filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				if d != nil && strings.HasPrefix(d.Name(), "bazel-") {
					return filepath.SkipDir
				}
				return nil
			}
			ext := filepath.Ext(p)
			if ext != ".rt" && ext != ".rs" && ext != ".antt" {
				return nil
			}
			src, err := os.ReadFile(p)
			if err != nil {
				errs = append(errs, p+": "+err.Error())
				return nil
			}
			rel, _ := filepath.Rel(root, p)
			if ext == ".antt" {
				a := ReadAntt(src, rel)
				for _, d := range a.Decls {
					kinds[d.Kind]++
				}
				files++
				return nil
			}
			mods := []string(nil)
			if strings.HasPrefix(rel, "src/") {
				m := strings.TrimSuffix(strings.TrimPrefix(rel, "src/"), "/mod"+ext)
				m = strings.TrimSuffix(m, "/lib"+ext)
				m = strings.TrimSuffix(m, "/main"+ext)
				if m != "" && m != "lib" && m != "main" {
					mods = strings.Split(m, "/")
				}
			}
			f, err := Parse(src, rel, mods)
			if err != nil {
				if len(errs) < 40 {
					errs = append(errs, err.Error())
				}
				errs = append(errs, "")
				return nil
			}
			files++
			fns += len(f.Fns)
			internal += f.Internal
			for _, fn := range f.Fns {
				clauses += len(fn.Clauses)
			}
			ghosts += len(f.Ghosts)
			return nil
		})
		var sizes []string
		for k, n := range kinds {
			sizes = append(sizes, fmt.Sprintf("%s=%d", k, n))
		}
		sort.Strings(sizes)
		t.Logf("%s: %d files, %d functions, %d clauses, %d ghosts, %d internal, %d unreadable, in %s", name, files, fns, clauses, ghosts, internal, len(errs), time.Since(start).Round(time.Millisecond))
		t.Logf("antt kinds: %s", strings.Join(sizes, " "))
		for _, e := range errs {
			t.Logf("  %s", e)
		}
	}
}
