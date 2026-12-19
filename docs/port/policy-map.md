# From F's checks to rex's

F kept its rules with about forty checks in a 50,000-line Rust program,
`xtask`. rex keeps the same rules and enforces more of them where the build
answers. `rx lint` prints the truth about every row; this page says what
became of each of F's checks and where the rule now lives. When this page and
`rx lint` disagree, `rx lint` is right and this page is a bug.

`xtask` itself is not ported: it was build orchestration written as a Rust
program, and in rex that is Bazel (RFC 0002).

## Three standings, strongest first

1. **The build refuses it.** A crate that breaks the rule cannot be built, by
   anybody, for any target. This is where a rule goes if a BUILD file can see
   the thing (`tools/bazel/crates.bzl`).
2. **A check reads the tree and fails.** For what a BUILD file cannot see: the
   inside of a source file, a document, a workflow. These are `rx`'s.
3. **A row says it is owed.** A check rex has not written is listed with the
   task that owes it, so that it is a row somebody can see and not a silence
   somebody has to notice.

## Enforced by the build

| F's rule                                   | rex                                                |
|--------------------------------------------|----------------------------------------------------|
| `unsafe_code = "forbid"` at the workspace root | nothing escapes a verdict outside `tools/policy/trusted.bzl` (RFC 0003) |
| internal path dependencies only; no unbounded wildcard | a dependency is an `rx_` crate or Rattle's library, or the file does not load |
| the frame is where `unsafe` is permitted   | the layers: a crate's directory says what it may name (RFC 0001) |
| `cargo kani`, `verus` harnesses            | the verdict on every build (RFC 0006)              |
| a deliberate defect is never armed by a build | `crate_features` is read for `mutate-…` by `lint-mutations` |

## Written in `rx`, each with a test that breaks it once

| check              | what it answers in F                                  |
|--------------------|-------------------------------------------------------|
| `lint-determinism` | the allow-list of sources of nondeterminism           |
| `lint-licensing`   | SPDX headers; nothing names `third_party/`            |
| `lint-frame`       | `lint-unsafe`: machine code, link directives and foreign interfaces outside the trusted base; a source file in no layer |
| `lint-percpu`      | a shared static in the frame outside the two named files |
| `lint-mutations`   | a deliberate defect on by default                     |
| `lint-registries`  | RFC, claim and intent numbers; every citation names an entry |
| `lint-claims`      | a claim is sound, and every claim a document cites exists |
| `lint-snapshot`    | the claims snapshot holds what the registry holds     |
| `lint-reproduce`   | a claim's command is one a stranger can run           |
| `lint-exits`       | a task has one exit; every need names a task; every owed check has the task that owes it |
| `lint-debt`        | an owed task has its row in the debt register         |
| `lint-decomposition` | no XL task without a decomposition                  |
| `lint-schedules`   | a scheduled workflow has a watcher that can say so   |
| `lint-gate`        | the pull-request gate runs what a session runs       |
| `lint-paths`       | every path fits a tar's name field                   |
| `lint-style`       | gofmt (F's was rustfmt and clippy)                   |
| `lint-build-file`  | new: the generated lint BUILD file is what the registry writes, so no check is left out of `bazel test //...` |

## Owed, with the task that owes each

| check                 | owes it  | what it will read                                   |
|-----------------------|----------|-----------------------------------------------------|
| `lint-stamp`          | `X2-B02` | the input path reads a clock exactly once           |
| `lint-boundary`       | `X1-B03` | the licence boundary, from the build's own graph    |
| `lint-units`          | `X2-B01` | every public `abi` field states its unit, epoch and zero |
| `lint-callbacks`      | `X2-B02` | no interface registers a callback                   |
| `lint-projections`    | `X7-B03` | no projection branches on text or label role        |
| `lint-testing-status` | `X0-B05` | `docs/TESTING-STATUS.md` says what `records/claims/` holds |
| `lint-claim-runs`     | `X5-P01` | every gating claim is compared to its bounds by a workflow |
| `lint-generations`    | `X6-B04` | every generation round-trips to a fixpoint          |
| `lint-manifests`      | `X5-B05` | every component manifest fits the manifest document |
| `lint-components`     | `X5-B05` | the components declared are the ones built          |
| `lint-datapath`       | `X5-B07` | each zero-copy crate moves bytes in one function    |
| `lint-owed`           | `X0-B05` | reversal conditions named and not paid             |
| `lint-token-pair`     | `X7-B03` | no `Rgb` without the `Token` pair it was checked against |

## Superseded, and why

| check             | why there is nothing left to check                              |
|-------------------|-----------------------------------------------------------------|
| `lint-arch-tests` | Rattle has one target; the row returns with a second (RFC 0011) |
| `lint-proofs`     | every build proves every crate (RFC 0006)                       |
| `lint-remap`      | Bazel builds under a constant exec root                         |
| `lint-pulls`      | no job pulls a private image; the row returns when one does     |
