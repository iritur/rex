# RFC 0008: Determinism is kept, with F's list and one door

- Status: accepted
- Date: 2026-12-19
- Affects: `kernel/env/`, `tools/policy/determinism.toml`,
  `tools/rx/internal/policy/checks.go` (`lint-determinism`), `host/`

## Decision

Every source of nondeterminism in the system passes through one crate, `env`
(the twin of F's `env`), and nothing else names one. The list of what may not
be named is F's, kept whole:

| token                            | because                                       |
|----------------------------------|-----------------------------------------------|
| `HashMap`, `HashSet`             | iteration order is seeded per process         |
| `f32`, `f64`                     | two processors need not agree, and one run is repeated exactly |
| `rdtsc`, `Instant::now`, `SystemTime::now`, `clock_gettime` | the clock is read through `env` |
| `thread_rng`, `getrandom`        | randomness comes through `env`                |
| `fn_addr`                        | an address is not a value another run reproduces |

`rx lint determinism` holds every source file under the three layers to the
list, reading code and not comments or string literals. An exception is an
entry in `tools/policy/determinism.toml` with its reason, which is a
reviewable diff. There are none for the system today. `host/` has two, both
for F's measurement harness, which records distributions as floating-point
quantiles and never runs in the image.

## Context

F's rule (its CONTRIBUTING.md and its RFC 0004) is that a run of the system is
a function of its seed and its commit: two runs of one commit are
byte-identical, and every claim F published is a comparison of such runs. The
rule is why `records/claims` can be inherited at all — a number about a
nondeterministic system is a number about one run — so it is kept before
anything else is.

Rattle's standard library is Rust's, brought across. Whether its `HashMap`
seeds its iteration order the way Rust's does is not known here, and this
record does not guess: the row stays until the language's own documentation or
a test in this tree shows the source is gone.

## Consequences

A kernel that must be repeatable is a kernel whose tests can be run twice and
compared. That is cheap here and expensive to add later, which is why this is
decided before the first crate is ported.

A host program is a program with an operating system and may take the time and
use floating point, but it says so in the allow-list first; nothing it computes
is part of a run the system repeats.

`lint-stamp` — the input path reads a clock exactly once — is owed (task
`X2-B02`), because it needs the ported input path to read.

## What would reverse this

The day Rattle's standard library makes iteration order deterministic by
construction and says so in a proof or in its reference, the `HashMap` and
`HashSet` rows go, with a citation in this record's history. A row leaves on
evidence and never on hope.

The day the project decides that a run is not repeated exactly — that a trace
is compared within a tolerance — this record is reversed, and every inherited
claim is re-read before any of them is trusted.

**Read 2026-12-20, after env came across:** the substrate needed no
allowance for itself — it defines the capabilities and leaves the reading of
the clock to the frame — which is the door-design holding, and the reason
the rest of the tree had zero determinism findings on import.
