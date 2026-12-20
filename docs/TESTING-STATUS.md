# Testing status: what exists, and what does not, today

This page is the state of the tree, so that the plan (`TODO.md`) is never
mistaken for it. It was written on 2026-12-19 and moved the same night, when
the compiler landed, and moved again on 2026-12-20, when the first crates
came across; every command named here was run on the development machine the
day its row moved; when reality moves, this page moves with it (A-01).

Read this first: **a Rattle compiler exists on the development machine,
recorded by the sum of its bytes, and the toolchain's proof is in. Twelve of
the twenty-seven crates under `kernel/`, `user/` and `host/` — every class-A
kernel library, X1-B01's whole list — compile in Rattle's dialect, prove with
the build, and run their unit tests in the gate. The other fifteen, the frame
and the components above it and the hosts, are slots.** Nothing says the
kernel boots, because it does not (RFC 0007). This page says exactly how far
all of that reaches.

## What runs today, and what it covers

| what | status | the command and what it said |
|---|---|---|
| The crate rules | **Built, refusals tested** | `bazel test //tools/bazel:all` — 5 tests pass; every refusal of `crates.bzl` is shown refusing |
| The Go tool and its parsers | **Built, tested** | `go test ./tools/rx/...` — all packages ok, against F's own files as fixtures; `bazel test //tools/rx/internal/...` — 6 targets pass |
| The policy checks | **32 written, all green** | `bazel test //tools/rx/lint:all` — 32 pass; `rx lint` reports 0 failed, 12 owed, 4 superseded |
| The build graph | **Loads** | `bazel query //...` loads with no errors over the twenty-seven crates |
| The map from F | **Reads** | `rx port map` — 28 rows, no gap other than twins not yet built |
| The entry layer's seed | **Boots** | `bazel test //kernel/entry:all` — `boot` passes uncached; QEMU runs an ELF32 image with a Multiboot 1 header, the serial log holds `rex entry: ok`, and the exit device ends the machine with 33. The harness was shown able to fail: a probe image ending with 35 against an expectation of 33 failed, with the serial log in the failure output |
| The toolchain | **Proved** | `bootstrap.sh` exited 0 in ten hours on this machine, below the stated need throughout; stages 4 and 5 are equal byte for byte; the sum is in `tools/toolchain/rattle.lock` (X0-B08). `bazel test //tools/smoke:smoke` passes: 22 minutes proving `@rattle//library/{core,alloc,std}` through this tree's rules, then Rattle's three crates built, proved and run to exit 42 (X0-B09) |
| The crates themselves | **Every class-A kernel library across and in the gate; the rest slots** | `bazel test //kernel/semantic:rx_semantic_test` — passes: semantic, the last of X1-B01's list, met the dialect's three walls and fell each by safe redesign (three generic `EMPTY` consts became `empty()` beside their `Default` impls, a slice-identity assertion became value equality, its own 69,623-byte source became two byte-exact `testdata` pieces), and its verdict and all 42 unit tests prove. Five of the seven crates that crossed this night (blob, zone, index, scene, input) proved on the first pass with nothing beyond the import's renames. The twelve reach the gate through their `rx_test` rows alone: a theorem is a build target, and the gate builds what a test names, so until a crate's row stands there the gate is green with its theorem red — abi's row was the first lesson of that kind. The other fifteen crates are slots and out of the gate |

## What `bazel test //...` means here, and what it does not

It is the one command a session runs, and on 2026-12-20 it passed uncached:
60 tests, exit 0. It means: the build rules refuse what they say they refuse,
the policy checks read the tree they say they read, the registries parse and
cross-check, no source file stands outside a layer, the entry layer's seed
boots and ends itself through the exit device, and the twelve crates across
prove with the build and run their unit tests. It builds only what its tests
need (`--build_tests_only`), so a crate with no test of its own is still not
built by it: the fifteen slots are outside the gate, and their truth is
`rx port status`'s, not the gate's.

Every suite this tree owns on purpose is green: `bazel test //tools/rx/lint:all`
(32), `bazel test //tools/bazel:all` and `bazel test //tools/rx/internal/...`
(15), `bazel test //kernel/entry:all` (1), and the twelve crates' `rx_test`
targets (12). The smoke test that says the toolchain proves is out of the gate
on purpose — `manual`, because it needs the compiler a machine has only after
the bootstrap — and passed on this machine (X0-B09). A stage the tree cannot
run yet is a row in `TODO.md`, not a target that can pass.

## The claims

`records/claims/` holds 37 entries, all inherited from F, all `pending`, none
measured. `rx claims` lists them; `rx claim <name>` prints one and exits 3,
because no workload of rex exists to measure it. The split F published —
22 gating, 14 pending, 1 tracked — is recorded in each file's header as F's
evidence about F, and is deliberately not carried into rex's statuses: a gate
over a workload that does not exist is green for the worst reason
(`records/claims/README.md`).

## The machine

`rx doctor` exits 0 on this machine since the bootstrap: every row ok. The
bootstrap ran below the stated need throughout — 4 threads against 12, 15.5
GiB against 32, a 32 GiB disk swapfile armed and never touched — and the
warning rows stay warnings, because the next machine that runs a bootstrap
or a full claims re-run is a different arithmetic. The full table is one
command away and is not reproduced here, because a copy of it would be two
places for one truth.

## What holds this page to the registry

The check `lint-testing-status` — written since X0-B05 closed — compares the
count of entries this page states against what `records/claims/` holds, the
same way F's version of this page was held to its registry. It reads one
sentence of the page; the rest of it — the crate rows, the suite counts, the
machine — moves on the cadence in `TODO.md` A-01, which is still the only
mechanism that moves this page when a layer changes status, and which is why
this edit is in the same commit as the layer's move.
