// SPDX-License-Identifier: Apache-2.0 OR MIT

package registries

import (
	"bytes"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/BurntSushi/toml"
)

// The nested shapes of a Claim, under names short enough for a literal. They
// are aliases, so a value of one is a value of the field's own type.
type (
	baseline = struct{ System, Path, Notes string }
	owner    = struct{ Document, Section, Notes string }
	workload = struct {
		Path          string
		Repeat, Batch int
		Notes         string
	}
	metrics = struct {
		Primary   string
		Secondary []string
	}
	hardware  = struct{ Runner, Notes string }
	reproduce = struct{ Command string }
)

func testdata(t *testing.T, name string) []byte {
	t.Helper()
	src, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("reading testdata/%s: %v", name, err)
	}
	return src
}

// claimOf reads a fixture through the parser, under the path it has in F.
func claimOf(t *testing.T, file string) Claim {
	t.Helper()
	c, err := ParseClaim("claims/"+file, testdata(t, file))
	if err != nil {
		t.Fatalf("ParseClaim(%s): %v", file, err)
	}
	return c
}

func TestParseClaim(t *testing.T) {
	cases := []struct {
		name string
		path string
		file string
		want Claim
	}{
		{
			name: "a pending claim with a baseline to beat",
			path: "claims/0001-ring-submit-latency.toml",
			file: "0001-ring-submit-latency.toml",
			want: Claim{
				Path:      "claims/0001-ring-submit-latency.toml",
				Number:    "0001",
				Name:      "ring-submit-latency",
				Status:    "pending",
				Milestone: "M5",
				Statement: "A single ring submission with a warm cache costs less than 50 ns at p99, and at\n" +
					"least 5x less than an equivalent system call on a tuned Linux baseline.\n",
				Baseline: baseline{
					System: "linux-6.x-tuned",
					Path:   "claims/baselines/linux-6.x-tuned",
					Notes: "io_uring enabled and SQPOLL permitted, SCHED_FIFO for the workload rather than " +
						"sched_ext with the argument written down, transparent huge pages on for the baseline " +
						"half, mitigations on and stated as a cost. Configured by someone trying to win. " +
						"Re-tuning produces a new versioned directory beside that one, never an edit to it.",
				},
				Owner: owner{
					Document: "docs/design/ring-scene-boot.html",
					Section:  "06",
					Notes: "The ring is the subsystem, and section 06 is where its cost table lives — the " +
						"same table this claim's diagnosis section quotes when a result comes in over 150 ns.",
				},
				Workload: workload{Path: "bench/src/bin/ring_submit.rs", Repeat: 1_000_000, Batch: 32},
				Metrics: metrics{
					Primary:   "ns_per_op_p99",
					Secondary: []string{"instructions_per_op", "joules_per_op", "ns_per_op_p999"},
				},
				Threshold: map[string]map[string]float64{
					"ns_per_op_p99":     {"max": 50},
					"ratio_vs_baseline": {"min": 5},
				},
				Hardware: hardware{
					Runner: "runner-class-A",
					Notes:  "Shared cloud instances cannot produce defensible tail latency.",
				},
				Reproduce: reproduce{Command: "cargo xtask claim ring-submit-latency"},
				Diagnosis: map[string]string{
					"over_150ns": "false sharing — check cache-line alignment on the cursors first",
					"flat_batch": "the batch is not being amortised; you are publishing per entry",
				},
			},
		},
		{
			name: "a tracked claim with no baseline of its own",
			path: "claims/0003-boot-to-m0.toml",
			file: "0003-boot-to-m0.toml",
			want: Claim{
				Path:      "claims/0003-boot-to-m0.toml",
				Number:    "0003",
				Name:      "boot-to-m0",
				Status:    "tracked",
				Milestone: "M0",
				Statement: "The kernel reaches `M0 ok` in under 50 ms from its first instruction, measured\n" +
					"on the timestamp counter and excluding the loader and the emulator's own\n" +
					"start-up. Recorded per boot across a run of boots, as a distribution.\n",
				Baseline: baseline{
					System: "none",
					Notes: "There is no baseline and there should not be one. A Linux boot and this are " +
						"not the same event — this reaches a serial line and a frame allocator, not a " +
						"userland — so a ratio here would be a comparison of two different definitions " +
						"dressed as a result. The comparison that would mean something is against this " +
						"project's own earlier self, which is what a tracked claim and a stored history give.",
				},
				Owner: owner{
					Document: "docs/the-long-plan.html",
					Section:  "08",
					Notes: "Nothing in the design documents owns boot time, and this claim does not " +
						"pretend otherwise. What owns it is the release contract: boot time is part of " +
						"what a stranger observes reproducing anything at all, and section 08 is where " +
						"that obligation is stated. A claim whose owner is a process rather than a " +
						"subsystem is a claim that should stay `tracked`.",
				},
				Workload: workload{
					Path:   "xtask: cargo xtask claim boot-to-m0",
					Repeat: 10,
					Batch:  1,
					Notes: "Ten boots, each a fresh machine, one observation each. Ten rather than one " +
						"because a single boot is not a distribution and this registry does not store " +
						"summaries; ten rather than a hundred because each one is a full emulator " +
						"start-up and this is a tracked number, not a gating one.",
				},
				Metrics: metrics{
					Primary:   "ns_to_m0_p50",
					Secondary: []string{"ns_to_m0_p99", "ns_to_m0_max"},
				},
				Threshold: map[string]map[string]float64{
					"ns_to_m0_p50": {"max": 50_000_000},
				},
				Hardware: hardware{
					Runner: "runner-class-A",
					Notes: "Under emulation this measures TCG, and F_ENVIRONMENT refuses to record it — " +
						"see bench/src/lib.rs, MEASUREMENT_ENVIRONMENTS. The boot still runs and the " +
						"distribution is still drawn, because a number worth looking at and a number " +
						"worth publishing are different things.",
				},
				Reproduce: reproduce{Command: "cargo xtask claim boot-to-m0"},
				Diagnosis: map[string]string{
					"step_change":    "a milestone added work to the boot path; check TODO.md before profiling anything",
					"bimodal":        "the emulator, not the kernel — TCG start-up varies with what else the host is doing, which is why this claim names a runner class",
					"zero_or_absent": "tsc_khz was never calibrated, so the conversion has no divisor; the boot got as far as printing but not as far as the APIC",
				},
			},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseClaim(c.path, testdata(t, c.file))
			if err != nil {
				t.Fatalf("ParseClaim: %v", err)
			}
			if !reflect.DeepEqual(got, c.want) {
				t.Fatalf("ParseClaim =\n%+v\nwant\n%+v", got, c.want)
			}
		})
	}
}

func TestParseClaimErrors(t *testing.T) {
	ring := testdata(t, "0001-ring-submit-latency.toml")
	const path = "claims/0001-ring-submit-latency.toml"
	cases := []struct {
		name string
		path string
		src  []byte
		want string
	}{
		{
			name: "a name that is not the one in the file name",
			path: "claims/0001-timer-jitter.toml",
			src:  ring,
			want: `claims/0001-timer-jitter.toml: states name "ring-submit-latency", and its file name says "timer-jitter"`,
		},
		{
			name: "a name of another case",
			path: "claims/0001-Ring-Submit-Latency.toml",
			src:  ring,
			want: `states name "ring-submit-latency", and its file name says "Ring-Submit-Latency"`,
		},
		{
			name: "no name",
			path: path,
			src:  []byte("status = \"pending\"\n"),
			want: path + ": states no name",
		},
		{
			name: "an empty file",
			path: path,
			src:  nil,
			want: path + ": states no name",
		},
		{
			name: "a file name with no number",
			path: "claims/ring-submit-latency.toml",
			src:  ring,
			want: "claims/ring-submit-latency.toml: file name is not NNNN-name.toml",
		},
		{
			name: "a number of three digits",
			path: "claims/001-ring-submit-latency.toml",
			src:  ring,
			want: "file name is not NNNN-name.toml",
		},
		{
			name: "no name after the number",
			path: "claims/0001-.toml",
			src:  ring,
			want: "file name is not NNNN-name.toml",
		},
		{
			name: "a number glued to its name",
			path: "claims/0001ring-submit-latency.toml",
			src:  ring,
			want: "file name is not NNNN-name.toml",
		},
		{
			name: "not a TOML file",
			path: "claims/0001-ring-submit-latency.json",
			src:  ring,
			want: "file name is not NNNN-name.toml",
		},
		{
			name: "the README beside the claims",
			path: "claims/README.md",
			src:  []byte("# Claims registry\n"),
			want: "claims/README.md: file name is not NNNN-name.toml",
		},
		{
			name: "TOML that does not parse",
			path: path,
			src:  []byte("name = \n"),
			want: path + ": ",
		},
		{
			name: "a repeat that is not a number",
			path: path,
			src:  []byte("name = \"ring-submit-latency\"\n[workload]\nrepeat = \"many\"\n"),
			want: path + ": ",
		},
		{
			name: "a threshold bound that is neither a number nor a metric",
			path: path,
			src:  []byte("name = \"ring-submit-latency\"\n[threshold]\nns_per_op_p99 = { max = true }\n"),
			want: path + ": threshold ns_per_op_p99.max is a bool, not a number or the name of a metric",
		},
		{
			name: "a threshold bound that is a list",
			path: path,
			src:  []byte("name = \"ring-submit-latency\"\n[threshold]\nns_per_op_p99 = { max = [1, 2] }\n"),
			want: path + ": threshold ns_per_op_p99.max is a []interface {}, not a number or the name of a metric",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := ParseClaim(c.path, c.src)
			if err == nil {
				t.Fatalf("ParseClaim returned %+v and no error", got)
			}
			if !strings.Contains(err.Error(), c.want) {
				t.Fatalf("the error is %q, and does not say %q", err, c.want)
			}
			if !reflect.DeepEqual(got, Claim{}) {
				t.Fatalf("ParseClaim returned %+v beside its error", got)
			}
		})
	}
}

// F's claims/0013 bounds a latency at a multiple of another metric, which a
// float cannot hold: the number and the metric are kept apart, and neither
// is dropped.
func TestParseClaimRelativeThreshold(t *testing.T) {
	src := []byte("name = \"deadline-overtake-latency\"\n" +
		"[threshold]\n" +
		"ns_hard_read_wait_ordered_p99 = { max_multiple_of = \"ns_uncontended_read\", value = 2 }\n" +
		"ns_hard_read_wait_arrival_p99 = { min_multiple_of = \"ns_uncontended_read\", value = 5.5 }\n" +
		"hard_reads_overtaking = { min = 1, max = 10_000 }\n")
	got, err := ParseClaim("claims/0013-deadline-overtake-latency.toml", src)
	if err != nil {
		t.Fatalf("ParseClaim: %v", err)
	}
	wantThreshold := map[string]map[string]float64{
		"ns_hard_read_wait_ordered_p99": {"value": 2},
		"ns_hard_read_wait_arrival_p99": {"value": 5.5},
		"hard_reads_overtaking":         {"min": 1, "max": 10_000},
	}
	wantRelative := map[string]map[string]string{
		"ns_hard_read_wait_ordered_p99": {"max_multiple_of": "ns_uncontended_read"},
		"ns_hard_read_wait_arrival_p99": {"min_multiple_of": "ns_uncontended_read"},
	}
	if !reflect.DeepEqual(got.Threshold, wantThreshold) || !reflect.DeepEqual(got.RelativeTo, wantRelative) {
		t.Fatalf("thresholds are %v, relative to %v; want %v and %v", got.Threshold, got.RelativeTo, wantThreshold, wantRelative)
	}

	// The decode leans on the outer table hiding the Claim's: the file's
	// bounds land in the one that holds anything, and none in the one that
	// holds floats, which is what lets the string survive to be sorted.
	var file claimText
	if _, err := toml.Decode(string(src), &file); err != nil {
		t.Fatalf("decoding the fixture: %v", err)
	}
	if file.Claim.Threshold != nil || len(file.Threshold) != 3 {
		t.Fatalf("the table decoded into %v and %v, want the outer one alone, with three metrics", file.Claim.Threshold, file.Threshold)
	}

	// An empty table is no table: claims/0011 leaves its thresholds
	// deliberately absent until a machine can produce one.
	empty, err := ParseClaim("claims/0011-reservation-margin.toml", []byte("name = \"reservation-margin\"\n\n[threshold]\n# Deliberately absent.\n"))
	if err != nil {
		t.Fatalf("ParseClaim: %v", err)
	}
	if empty.Threshold != nil || empty.RelativeTo != nil {
		t.Fatalf("an empty [threshold] reads as %v, relative to %v; want none", empty.Threshold, empty.RelativeTo)
	}
}

// soundClaim is F's first claim as rex would write it: the command runs
// through `rx`, and the two paths it names are on disk.
func soundClaim(t *testing.T) (Claim, func(string) bool, func(string) bool) {
	t.Helper()
	c := claimOf(t, "0001-ring-submit-latency.toml")
	c.Reproduce.Command = "rx claim ring-submit-latency"
	exists := func(path string) bool {
		return path == c.Baseline.Path || path == c.Owner.Document
	}
	known := func(command string) bool { return command == "claim" }
	return c, exists, known
}

func TestProblems(t *testing.T) {
	good, exists, known := soundClaim(t)
	if got := Problems(good, exists, known); len(got) != 0 {
		t.Fatalf("a sound claim has the problems %q", got)
	}

	cases := []struct {
		name   string
		change func(c *Claim)
		exists func(string) bool
		known  func(string) bool
		want   string
	}{
		{
			name:   "a status outside the three",
			change: func(c *Claim) { c.Status = "mooted" },
			exists: exists, known: known,
			want: `status "mooted" is not pending, tracked or gating`,
		},
		{
			name:   "no status",
			change: func(c *Claim) { c.Status = "" },
			exists: exists, known: known,
			want: `status "" is not pending, tracked or gating`,
		},
		{
			name:   "no name",
			change: func(c *Claim) { c.Name = "" },
			exists: exists, known: known,
			want: "name is empty",
		},
		{
			name:   "no statement",
			change: func(c *Claim) { c.Statement = "  \n" },
			exists: exists, known: known,
			want: "statement is empty",
		},
		{
			name:   "no reproduce command",
			change: func(c *Claim) { c.Reproduce.Command = " " },
			exists: exists, known: known,
			want: "reproduce command is empty",
		},
		{
			name:   "no primary metric",
			change: func(c *Claim) { c.Metrics.Primary = "" },
			exists: exists, known: known,
			want: "primary metric is empty",
		},
		{
			name:   "no owner document",
			change: func(c *Claim) { c.Owner.Document = "" },
			exists: exists, known: known,
			want: "owner document is empty",
		},
		{
			name:   "an owner document that is not there",
			change: func(c *Claim) {},
			exists: func(path string) bool { return path != good.Owner.Document },
			known:  known,
			want:   "owner document docs/design/ring-scene-boot.html is missing",
		},
		{
			name:   "a baseline path that is not there",
			change: func(c *Claim) {},
			exists: func(path string) bool { return path != good.Baseline.Path },
			known:  known,
			want:   "baseline path claims/baselines/linux-6.x-tuned is missing",
		},
		{
			name:   "a command that does not go through rx",
			change: func(c *Claim) { c.Reproduce.Command = "cargo xtask claim ring-submit-latency" },
			exists: exists, known: known,
			want: `reproduce command "cargo xtask claim ring-submit-latency" does not start with "rx "`,
		},
		{
			name:   "rx and nothing after it",
			change: func(c *Claim) { c.Reproduce.Command = "rx " },
			exists: exists, known: known,
			want: `reproduce command "rx " names no command after "rx"`,
		},
		{
			name:   "rx with only spaces after it",
			change: func(c *Claim) { c.Reproduce.Command = "rx   " },
			exists: exists, known: known,
			want: `reproduce command "rx   " names no command after "rx"`,
		},
		{
			name:   "rx alone",
			change: func(c *Claim) { c.Reproduce.Command = "rx" },
			exists: exists, known: known,
			want: `reproduce command "rx" does not start with "rx "`,
		},
		{
			name:   "a leading space before rx",
			change: func(c *Claim) { c.Reproduce.Command = " rx claim ring-submit-latency" },
			exists: exists, known: known,
			want: `reproduce command " rx claim ring-submit-latency" does not start with "rx "`,
		},
		{
			name:   "a command rx does not have",
			change: func(c *Claim) { c.Reproduce.Command = "rx frobnicate ring-submit-latency" },
			exists: exists, known: known,
			want: `reproduce command "rx frobnicate ring-submit-latency" names "frobnicate", which is not a command`,
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			claim := good
			c.change(&claim)
			got := Problems(claim, c.exists, c.known)
			if len(got) != 1 {
				t.Fatalf("Problems = %q, want exactly one", got)
			}
			if got[0] != c.want {
				t.Fatalf("Problems = %q, want %q", got[0], c.want)
			}
		})
	}
}

func TestProblemsOnShapesThatAreSound(t *testing.T) {
	// No baseline path is no missing baseline: claim 0003 measures against
	// the project's own earlier self.
	c := claimOf(t, "0003-boot-to-m0.toml")
	c.Reproduce.Command = "rx claim boot-to-m0"
	ownerIsThere := func(path string) bool { return path == c.Owner.Document }
	if got := Problems(c, ownerIsThere, func(string) bool { return true }); len(got) != 0 {
		t.Fatalf("a claim with no baseline path has the problems %q", got)
	}

	// Without a checker, nothing is reported for the question it answers.
	good, _, _ := soundClaim(t)
	good.Reproduce.Command = "rx frobnicate ring-submit-latency"
	good.Baseline.Path, good.Owner.Document = "nowhere", "nowhere"
	if got := Problems(good, nil, nil); len(got) != 0 {
		t.Fatalf("Problems = %q with no checker, want none", got)
	}
	if got := Problems(good, nil, func(string) bool { return false }); len(got) != 1 {
		t.Fatalf("Problems = %q with only known given, want the one unknown command", got)
	}
}

func TestProblemsAllAtOnce(t *testing.T) {
	nothing := func(string) bool { return false }
	got := Problems(Claim{}, nothing, nothing)
	want := []string{
		`status "" is not pending, tracked or gating`,
		"name is empty",
		"statement is empty",
		"reproduce command is empty",
		"primary metric is empty",
		"owner document is empty",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Problems = %q, want %q", got, want)
	}
}

// snapshotWant is F's claims 0001 and 0003 as the snapshot writes them.
var snapshotWant = []byte(`{
  "claims": [
    {
      "number": "0001",
      "name": "ring-submit-latency",
      "status": "pending",
      "milestone": "M5",
      "primary": "ns_per_op_p99",
      "threshold": {
        "ns_per_op_p99": {
          "max": 50
        },
        "ratio_vs_baseline": {
          "min": 5
        }
      }
    },
    {
      "number": "0003",
      "name": "boot-to-m0",
      "status": "tracked",
      "milestone": "M0",
      "primary": "ns_to_m0_p50",
      "threshold": {
        "ns_to_m0_p50": {
          "max": 50000000
        }
      }
    }
  ]
}
`)

func TestSnapshot(t *testing.T) {
	one, three := claimOf(t, "0001-ring-submit-latency.toml"), claimOf(t, "0003-boot-to-m0.toml")
	for _, order := range []struct {
		name   string
		claims []Claim
	}{
		{"in the registry's order", []Claim{one, three}},
		{"in the other order", []Claim{three, one}},
	} {
		t.Run(order.name, func(t *testing.T) {
			got, err := Snapshot(order.claims)
			if err != nil {
				t.Fatalf("Snapshot: %v", err)
			}
			if !bytes.Equal(got, snapshotWant) {
				t.Fatalf("Snapshot =\n%s\nwant\n%s", got, snapshotWant)
			}
		})
	}
	again, err := Snapshot([]Claim{three, one})
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if !bytes.Equal(again, snapshotWant) {
		t.Fatalf("Snapshot is not the same bytes on a second call:\n%s", again)
	}
}

func TestSnapshotEdges(t *testing.T) {
	cases := []struct {
		name   string
		claims []Claim
		want   string
	}{
		{
			name:   "no claims",
			claims: nil,
			want:   "{\n  \"claims\": []\n}\n",
		},
		{
			name: "a claim with no threshold table",
			claims: []Claim{{
				Number: "0002", Name: "timer-jitter", Status: "pending", Milestone: "M2",
				Metrics: metrics{Primary: "ns_p99"},
			}},
			want: "{\n  \"claims\": [\n    {\n      \"number\": \"0002\",\n      \"name\": \"timer-jitter\",\n" +
				"      \"status\": \"pending\",\n      \"milestone\": \"M2\",\n      \"primary\": \"ns_p99\",\n      \"threshold\": {}\n    }\n  ]\n}\n",
		},
		{
			name: "keys are written sorted whatever the map order",
			claims: []Claim{{
				Threshold: map[string]map[string]float64{"zeta": {"min": 1}, "alpha": {"max": 2, "floor": 3.5}},
			}},
			want: "{\n  \"claims\": [\n    {\n      \"number\": \"\",\n      \"name\": \"\",\n      \"status\": \"\",\n" +
				"      \"milestone\": \"\",\n      \"primary\": \"\",\n      \"threshold\": {\n        \"alpha\": {\n          \"floor\": 3.5,\n          \"max\": 2\n" +
				"        },\n        \"zeta\": {\n          \"min\": 1\n        }\n      }\n    }\n  ]\n}\n",
		},
		{
			name: "characters an HTML page would escape are written as they are",
			claims: []Claim{{
				Number: "0004", Name: "a<b&c>d", Status: "gating", Milestone: "E1",
				Metrics: metrics{Primary: `"x"'`},
			}},
			want: "{\n  \"claims\": [\n    {\n      \"number\": \"0004\",\n      \"name\": \"a<b&c>d\",\n" +
				"      \"status\": \"gating\",\n      \"milestone\": \"E1\",\n      \"primary\": \"\\\"x\\\"'\",\n      \"threshold\": {}\n    }\n  ]\n}\n",
		},
		{
			name: "two claims under one number keep the order they were given",
			claims: []Claim{
				{Number: "0005", Name: "first"},
				{Number: "0005", Name: "second"},
				{Number: "0004", Name: "earlier"},
			},
			want: "{\n  \"claims\": [\n    {\n      \"number\": \"0004\",\n      \"name\": \"earlier\",\n" +
				"      \"status\": \"\",\n      \"milestone\": \"\",\n      \"primary\": \"\",\n      \"threshold\": {}\n    },\n" +
				"    {\n      \"number\": \"0005\",\n      \"name\": \"first\",\n      \"status\": \"\",\n      \"milestone\": \"\",\n" +
				"      \"primary\": \"\",\n      \"threshold\": {}\n    },\n    {\n      \"number\": \"0005\",\n      \"name\": \"second\",\n" +
				"      \"status\": \"\",\n      \"milestone\": \"\",\n      \"primary\": \"\",\n      \"threshold\": {}\n    }\n  ]\n}\n",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Snapshot(c.claims)
			if err != nil {
				t.Fatalf("Snapshot: %v", err)
			}
			if string(got) != c.want {
				t.Fatalf("Snapshot =\n%s\nwant\n%s", got, c.want)
			}
		})
	}
}

func TestSnapshotRefusesWhatJSONCannotWrite(t *testing.T) {
	_, err := Snapshot([]Claim{{Threshold: map[string]map[string]float64{"ns": {"max": math.Inf(1)}}}})
	if err == nil {
		t.Fatalf("Snapshot wrote an infinite threshold")
	}
	if !strings.Contains(err.Error(), "Inf") {
		t.Fatalf("the error is %q, and does not name the value", err)
	}
}
