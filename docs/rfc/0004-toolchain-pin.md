# RFC 0004: One file pins the toolchain, and `rx doctor` holds the machine to it

- Status: accepted
- Date: 2026-12-19
- Affects: `tools/toolchain/pin.toml`, `tools/toolchain/rattle.lock`,
  `.bazelversion`, `MODULE.bazel`, `rx doctor`, `RELEASING.md`

## Decision

`tools/toolchain/pin.toml` names every version the build depends on and the
SHA-256 of everything a person downloads by hand: Bazelisk, Go, the Rattle
commit, the nightly Rust and its musl target that AnTT is built with, the
emulator's package. `.bazelversion` holds one literal, Bazel's version, and it
is Rattle's own.

`tools/toolchain/rattle.lock` is written by `rx doctor --record` and never by
hand: the SHA-256 of the compiler a machine built, at the commit of the pin.
Every number and every proof this project records is recorded against that sum.

`rx doctor` holds the machine to the pin and says, for each row, what was
found, what is needed, and what its absence blocks. It installs nothing.

Bumping anything in the pin is its own reviewable commit, followed by a full
re-run of the claims (`records/claims/README.md`). It is never a side effect of
another change.

## Context

Rattle has no prebuilt compiler. `bootstrap.sh` builds one: AnTT by a nightly
Rust nobody else uses, then five stages of the compiler in itself, four to six
hours on twelve cores with 32 GiB. A machine that starts that build without
knowing it is below the need loses an afternoon to a death in stage 2 or later.

F priced a toolchain bump as a full claims re-run because the toolchain of the
compiler is part of every number it ever produced. rex keeps the price and
makes the reason checkable: the lock says which compiler produced a number,
and a machine whose compiler differs is told so before it measures.

Bazel fetches Go itself, from `go.mod`, and checks its sum. The pin repeats
the version for a machine that wants `go test` outside Bazel, and `rx doctor`
says whether the one on `PATH` agrees with the one the build uses.

## Consequences

A session on a new machine runs one command and learns whether it can build,
what it cannot, and why. The first build of the logic is not where a machine
discovers it has 16 GiB.

The lock is per machine and is committed when the machine is the one that
measures. A checkout with no lock is a checkout that has measured nothing.

Two files must agree — `.bazelversion` here and in Rattle's own folder — and
`rx doctor` is what holds them together; Bazelisk reads the file literally, so
the reason lives in `MODULE.bazel`'s comment and not beside the number.

## What would reverse this

The day Rattle publishes its compiler as a binary with a sum, the lock and the
pin's Rattle section say the same thing twice; the pin then names the published
sum, the bootstrap becomes optional, and the RAM and cores rows go.

The day Bazel can fetch the compiler itself as a repository with a checksum,
`pin.toml`'s Rattle section is a comment and the rule about bumps stays: the
version is still part of every number.

**Read 2026-12-20, after the first bootstrap on this project's own machine:**
ten hours, below the stated need throughout, exit 0, stages 4 and 5 equal —
and the lock is what made the result trustworthy rather than anecdotal: one
sum, written by `rx doctor --record`, naming every proof since.
