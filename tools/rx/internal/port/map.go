// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

// Route says how a crate of F is ported; the package doc says what each
// one means.
type Route string

// The six routes.
const (
	RouteDialect  Route = "dialect"
	RouteRattle   Route = "rattle"
	RouteEntry    Route = "entry"
	RouteHost     Route = "host"
	RouteReplaced Route = "replaced"
	RouteDeferred Route = "deferred"
)

// Crate is one row of the map: a crate of F and its twin in rex.
type Crate struct {
	F      string   // directory in F
	Rex    []string // rex crate (target) names
	Route  Route
	Status string
	Note   string
}

// Map is port/map.toml.
type Map struct{ Crates []Crate }

// LoadMap reads port/map.toml. It is an error for two rows to name one F
// crate, for a row to have no rex crate unless its route is replaced or
// deferred, or for a route outside the six.
func LoadMap(src []byte) (Map, error) {
	var file struct {
		Crates []struct {
			F      string   `toml:"f"`
			Rex    []string `toml:"rex"`
			Route  string   `toml:"route"`
			Status string   `toml:"status"`
			Note   string   `toml:"note"`
		} `toml:"crate"`
	}
	if err := toml.Unmarshal(src, &file); err != nil {
		return Map{}, fmt.Errorf("port/map.toml: %w", err)
	}
	m := Map{Crates: make([]Crate, 0, len(file.Crates))}
	seen := map[string]int{}
	for i, row := range file.Crates {
		if row.F == "" {
			return Map{}, fmt.Errorf("port/map.toml: crate %d names no F crate", i+1)
		}
		if j, dup := seen[row.F]; dup {
			return Map{}, fmt.Errorf("port/map.toml: crates %d and %d name one F crate, %q", j+1, i+1, row.F)
		}
		seen[row.F] = i
		if !validRoute(Route(row.Route)) {
			return Map{}, fmt.Errorf("port/map.toml: %s: route %q is not one of the six", row.F, row.Route)
		}
		if len(row.Rex) == 0 && Route(row.Route) != RouteReplaced && Route(row.Route) != RouteDeferred {
			return Map{}, fmt.Errorf("port/map.toml: %s is %s and names no rex crate", row.F, row.Route)
		}
		m.Crates = append(m.Crates, Crate{
			F:      row.F,
			Rex:    row.Rex,
			Route:  Route(row.Route),
			Status: row.Status,
			Note:   row.Note,
		})
	}
	return m, nil
}

func validRoute(r Route) bool {
	switch r {
	case RouteDialect, RouteRattle, RouteEntry, RouteHost, RouteReplaced, RouteDeferred:
		return true
	}
	return false
}

// Gaps compares the map with what exists. `f` is F's workspace and `exists`
// says whether a rex crate is there (its BUILD.bazel). It returns, as short
// sentences: an F crate with no row; a row whose F crate does not exist; a
// row whose rex crate does not exist.
func (m Map) Gaps(f []FCrate, exists func(crate string) bool) []string {
	row := make(map[string]bool, len(m.Crates))
	for _, c := range m.Crates {
		row[c.F] = true
	}
	inF := make(map[string]bool, len(f))
	var out []string
	for _, c := range f {
		inF[c.Dir] = true
		if !row[c.Dir] {
			out = append(out, fmt.Sprintf("%s: F crate with no row in port/map.toml", c.Dir))
		}
	}
	for _, c := range m.Crates {
		if !inF[c.F] {
			out = append(out, fmt.Sprintf("%s: a row names an F crate that does not exist", c.F))
		}
		for _, rex := range c.Rex {
			if !exists(rex) {
				out = append(out, fmt.Sprintf("%s: the twin of %s is not in rex", rex, c.F))
			}
		}
	}
	return out
}

// RouteFor says how a crate should be ported from what its scan found:
// xtask is "replaced"; bench and sim are "host"; otherwise the scan's class
// gives A -> "dialect", B -> "rattle", C -> "entry".
func RouteFor(c FCrate) Route {
	switch c.Dir {
	case "xtask":
		return RouteReplaced
	case "bench", "sim":
		return RouteHost
	}
	switch c.Summary.Class {
	case Privileged:
		return RouteEntry
	case Unsafe:
		return RouteRattle
	}
	return RouteDialect
}
