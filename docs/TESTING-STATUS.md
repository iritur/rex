# Testing status: what exists, and what does not, today

This page is the state of the tree, so that the plan (`TODO.md`) is never
mistaken for it. It was written on 2026-12-19 and moved the same night, when
the compiler landed; every command named here was run on the development
machine that day; when reality moves, this page moves with it (A-01).

Read this first: **a Rattle compiler exists on the development machine,
recorded by the sum of its bytes, and the toolchain's proof is in. No line of
rex's operating system has been compiled.** The twenty-seven crates under
`kernel/`, `user/` and `host/` are slots. What is tested is everything around
the code, and this page says exactly how far that reaches.

## What runs today, and what it covers

| what | status | the command and what it said |
|---|---|---|
| The crate rules | **Built, refusals tested** | `bazel test //tools/bazel:all` — 5 tests pass; every refusal of `crates.bzl` is shown refusing |
| The Go tool and its parsers | **Built, tested** | `go test ./tools/rx/...` — all packages ok, against F's own files as fixtures; `bazel test //tools/rx/internal/...` — 6 targets pass |
| The policy checks | **17 written, all green** | `bazel test //tools/rx/lint:all` — 17 pass; `rx lint` reports 0 failed, 13 owed, 4 superseded |
| The build graph | **Loads** | `bazel query //...` loads with no errors over the 27 slots |
| The map from F | **Reads** | `rx port map` — 28 rows, no gap other than twins not yet built |
| The entry layer's seed | **Boots** | `bazel test //kernel/entry:all` — `boot` passes uncached; QEMU runs an ELF32 image with a Multiboot 1 header, the serial log holds `rex entry: ok`, and the exit device ends the machine with 33. The harness was shown able to fail: a probe image ending with 35 against an expectation of 33 failed, with the serial log in the failure output |
| The toolchain | **Proved** | `bootstrap.sh` exited 0 in ten hours on this machine, below the stated need throughout; stages 4 and 5 are equal byte for byte; the sum is in `tools/toolchain/rattle.lock` (X0-B08). `bazel test //tools/smoke:smoke` passes: 22 minutes proving `@rattle//library/{core,alloc,std}` through this tree's rules, then Rattle's three crates built, proved and run to exit 42 (X0-B09) |
| The crates themselves | **`abi` across and in the gate; the rest slots** | `bazel test //kernel/abi:rx_abi_test` — passes: abi's theorem and its tests theorem build, and its unit tests run proved (about five minutes uncached, 2026-12-20). It reaches the gate through that `rx_test` row alone: a theorem is a build target, and the gate builds what a test names, so until the row stood there the gate was green with abi's theorem red. `env`, `hash`, `interface` and `text` are in the gate the same way. The other crates are slots and out of the gate |

## What `bazel test //...` means here, and what it does not

It is the one command a session runs, and on 2026-12-19 it passed uncached:
29 tests, exit 0. It means: the build rules refuse what they say they refuse,
the policy checks read the tree they say they read, the registries parse and
cross-check, no source file stands outside a layer, and the entry layer's
seed boots and ends itself through the exit device. It builds only what its
tests need (`--build_tests_only`), which is why it can be green while no
crate can build: the crates are the stage the tree has already said it
cannot run, and each one named explicitly fails honestly on the missing
compiler.

Every suite this tree owns on purpose is green: `bazel test //tools/rx/lint:all`
(17), `bazel test //tools/bazel:all` and `bazel test //tools/rx/internal/...`
(11), and `bazel test //kernel/entry:all` (1). The smoke test that would say
the toolchain proves is out of the gate on purpose and is still owed its
compiler. A stage the tree cannot run yet is a row in `TODO.md`, not a target
that can pass.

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

The check `lint-testing-status` — owed, `TODO.md` X0-B05 — will compare what
this page says against what `records/claims/` holds, the same way F's version
of this page was held to its registry. Until it is written, the cadence in
`TODO.md` A-01 is the only mechanism, which is why the owed row is visible in
`rx lint` instead of being left out.
