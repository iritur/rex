# Contributing

`AGENTS.md` has the rules and why each is a rule. This says how a change
moves through the tree. The process as a whole, with its reasons, is
`docs/sdlc.md`.

## The shape of a change

**A fix that changes no decision** is a commit with its test. It runs
`bazel test //...` green, it closes nothing in `TODO.md` unless a task existed
for it, and its message says what was wrong and what is now observed.

**Work that `TODO.md` already names** starts from the task. `rx todo` says
what is available and ranks it by what it unblocks. Take the task, do it, and
close its exit in the file with a line under `*exit:*` that says what was
seen — a test that passed, a number recorded, a document merged. A task whose
exit cannot be observed is marked `[~]` with its reason and keeps its clause
in `docs/TECHNICAL-DEBT.md`; it is never quietly dropped.

**A decision** is an RFC (`docs/rfc/0000-template.md`): what was decided, what
was true, what it costs, and what would reverse it. Widening the trusted base,
bumping the toolchain, adding a layer, changing what a number is measured on:
these are RFCs and not diffs. A draft is in force while it is a draft, because
the tree is built to it; accepting one is its own commit.

**Something larger than a task** starts as an intent (`records/intent/`):
what is wanted, what it is not, and a plan small enough to be wrong in
public. It becomes tasks in `TODO.md`, and the tasks carry the exits.

## What every change carries

- **Its test, shown able to fail.** A check that has never refused anything is
  indistinguishable from one that cannot. `tools/bazel/crates_test.bzl` shows
  every refusal of the crate rules; `tools/rx/internal/policy/policy_test.go`
  breaks each policy check's rule once.
- **Its BUILD file in order.** A new Go package gets one from
  `bazel run //:gazelle`, then the licence line as its first line. A new
  policy check rewrites `tools/rx/lint/BUILD.bazel` with
  `bazel run //tools/rx/cmd/rx -- lint -build-file -write`.
- **Its row in the map.** When a twin of an F crate moves — imported, builds,
  proved — its `status` in `port/map.toml` moves with it, in the same commit.
- **Nothing that escapes a verdict.** If the change needs `proved = False`, an
  axiom or foreign code outside `kernel/entry`, the build refuses it at load
  time, and the answer is an RFC or a weaker claim (RFC 0003).

## Commits

The subject says what is now true that was not: "The frame's page-table code
moves to the entry layer", not "Update files". The body says why, and it names
the task (`X3-B02`) or the RFC when there is one. A toolchain bump is its own
commit, always, and is followed by a full re-run of the claims.

Do not commit on the default branch what has not run `bazel test //...`.
Do not commit a number without the machine and the compiler sum it was
measured on (`records/claims/README.md`).

## Asking for review

`REVIEW.md` says what a reviewer looks at, in order. Make it possible: the
branch builds from a clean checkout, the test output is in the request, and
anything that was *not* verified is said in as many words. A reviewer who
finds an unverified claim presented as verified stops reading the rest.

## Licensing

Every file starts with `SPDX-License-Identifier: Apache-2.0 OR MIT` behind its
comment leader. Code brought in from elsewhere keeps the licence it came with
and is recorded in `NOTICE.md`; it is never relicensed by being here
(`LICENSING.md`).
