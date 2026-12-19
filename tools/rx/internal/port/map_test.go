// SPDX-License-Identifier: Apache-2.0 OR MIT

package port

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// The schema's own example, with a row that names no rex crate on each of the
// two routes allowed to.
const goodMap = `[[crate]]
f     = "abi"
rex   = ["rx_abi"]
route = "rattle"
status = "skeleton"

[[crate]]
f     = "kernel"
rex   = ["rx_kernel"]
route = "entry"
status = "skeleton"
note  = "arch/x86_64 is the trusted entry layer"

[[crate]]
f     = "xtask"
rex   = []
route = "replaced"

[[crate]]
f     = "someday"
route = "deferred"
`

func loadMap(t *testing.T, src string) Map {
	t.Helper()
	m, err := LoadMap([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestLoadMap(t *testing.T) {
	m := loadMap(t, goodMap)
	want := []Crate{
		{F: "abi", Rex: []string{"rx_abi"}, Route: RouteRattle, Status: "skeleton"},
		{F: "kernel", Rex: []string{"rx_kernel"}, Route: RouteEntry, Status: "skeleton", Note: "arch/x86_64 is the trusted entry layer"},
		{F: "xtask", Rex: []string{}, Route: RouteReplaced},
		{F: "someday", Route: RouteDeferred},
	}
	if !reflect.DeepEqual(m.Crates, want) {
		t.Errorf("LoadMap gave\n%+v\nwant\n%+v", m.Crates, want)
	}
}

func TestLoadMapFails(t *testing.T) {
	cases := []struct {
		name string
		src  string
	}{
		{
			name: "two rows name one F crate",
			src: "[[crate]]\nf = \"abi\"\nrex = [\"rx_abi\"]\nroute = \"rattle\"\n\n" +
				"[[crate]]\nf = \"abi\"\nrex = [\"rx_abi_again\"]\nroute = \"entry\"\n",
		},
		{
			name: "a dialect row with no rex crate",
			src:  "[[crate]]\nf = \"env\"\nroute = \"dialect\"\n",
		},
		{
			name: "a rattle row with no rex crate",
			src:  "[[crate]]\nf = \"ring\"\nrex = []\nroute = \"rattle\"\n",
		},
		{
			name: "an entry row with no rex crate",
			src:  "[[crate]]\nf = \"kernel\"\nroute = \"entry\"\n",
		},
		{
			name: "a host row with no rex crate",
			src:  "[[crate]]\nf = \"bench\"\nroute = \"host\"\n",
		},
		{
			name: "a route outside the six",
			src:  "[[crate]]\nf = \"env\"\nrex = [\"rx_env\"]\nroute = \"rattlee\"\n",
		},
		{
			name: "no route",
			src:  "[[crate]]\nf = \"env\"\nrex = [\"rx_env\"]\n",
		},
		{
			name: "a row that names no F crate",
			src:  "[[crate]]\nrex = [\"rx_none\"]\nroute = \"dialect\"\n",
		},
		{
			name: "not TOML",
			src:  "[[crate]]\nf = \n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			m, err := LoadMap([]byte(c.src))
			if err == nil {
				t.Fatalf("LoadMap gave %+v and no error, want an error", m.Crates)
			}
		})
	}
}

func TestGaps(t *testing.T) {
	f := []FCrate{{Dir: "abi"}, {Dir: "env"}, {Dir: "kernel"}}
	m := loadMap(t, `[[crate]]
f = "abi"
rex = ["rx_abi"]
route = "rattle"

[[crate]]
f = "ghost"
rex = ["rx_ghost"]
route = "rattle"

[[crate]]
f = "kernel"
rex = ["rx_kernel", "rx_kernel_arch"]
route = "entry"
`)
	exists := func(crate string) bool { return crate == "rx_abi" || crate == "rx_kernel_arch" }
	// In turn: an F crate with no row; a row with no F crate, whose rex crate
	// is still looked for; a rex crate that is not there.
	want := []string{
		"env: F crate with no row in port/map.toml",
		"ghost: a row names an F crate that does not exist",
		"rx_ghost: the twin of ghost is not in rex",
		"rx_kernel: the twin of kernel is not in rex",
	}
	if got := m.Gaps(f, exists); !reflect.DeepEqual(got, want) {
		t.Errorf("Gaps gave\n%q\nwant\n%q", got, want)
	}

	// With everything in place there is nothing to say.
	everything := func(string) bool { return true }
	if got := m.Gaps([]FCrate{{Dir: "abi"}, {Dir: "ghost"}, {Dir: "kernel"}}, everything); got != nil {
		t.Errorf("Gaps found %q where all is in place, want none", got)
	}
}

func TestRouteFor(t *testing.T) {
	cases := []struct {
		dir   string
		class Class
		want  Route
	}{
		{dir: "abi", class: Safe, want: RouteDialect},
		{dir: "ring", class: Unsafe, want: RouteRattle},
		{dir: "kernel", class: Privileged, want: RouteEntry},
		{dir: "user/init", class: Safe, want: RouteDialect},
		// The host tooling keeps its route whatever its scan says.
		{dir: "bench", class: Safe, want: RouteHost},
		{dir: "sim", class: Safe, want: RouteHost},
		{dir: "xtask", class: Safe, want: RouteReplaced},
		{dir: "xtask", class: Privileged, want: RouteReplaced},
		{dir: "bench", class: Privileged, want: RouteHost},
	}
	for _, c := range cases {
		got := RouteFor(FCrate{Dir: c.dir, Summary: Summary{Class: c.class}})
		if got != c.want {
			t.Errorf("%s of class %s routes %q, want %q", c.dir, c.class, got, c.want)
		}
	}
}

// TestRealMap reads the repository's port/map.toml and holds it against the
// real F when that is checked out: a row for every member and no other, each
// with the route its scan asks for.
func TestRealMap(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "port", "map.toml"))
	if err != nil {
		t.Skip("port/map.toml is not there to read")
	}
	m, err := LoadMap(data)
	if err != nil {
		t.Fatal(err)
	}
	row := map[string]Crate{}
	for _, c := range m.Crates {
		row[c.F] = c
		switch c.Status {
		case "skeleton", "imported", "builds", "proved", "contracted":
		case "replaced":
			// Only a row that is not ported at all has nothing to progress
			// through, and says so with the route's own word.
			if c.Route != RouteReplaced {
				t.Errorf("%s is %q and %q, and only a %s row has that status", c.F, c.Route, c.Status, RouteReplaced)
			}
		default:
			t.Errorf("%s is %q, which is no status the schema knows", c.F, c.Status)
		}
	}
	const froot = "/home/dimmus/f"
	if _, err := os.Stat(filepath.Join(froot, "Cargo.toml")); err != nil {
		t.Skip("F is not checked out at " + froot)
	}
	crates, err := LoadF(froot)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range crates {
		r, ok := row[c.Dir]
		if !ok {
			t.Errorf("%s is in F and has no row in port/map.toml", c.Dir)
			continue
		}
		if want := RouteFor(c); r.Route != want {
			t.Errorf("%s of class %s is routed %q, want %q", c.Dir, c.Summary.Class, r.Route, want)
		}
	}
	if len(m.Crates) != len(crates) {
		t.Errorf("the map has %d rows and F has %d members", len(m.Crates), len(crates))
	}
	// With every rex crate taken as present, only an F-side gap could show.
	everywhere := func(string) bool { return true }
	if got := m.Gaps(crates, everywhere); len(got) != 0 {
		t.Errorf("gaps on F's side: %q", got)
	}
}
