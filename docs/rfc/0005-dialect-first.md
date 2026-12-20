# RFC 0005: The dialect first, and contracts after

- Status: accepted
- Date: 2026-12-19
- Affects: `port/map.toml`, `docs/port/porting.md`, every `kernel/*/src/lib.rs`
  and `user/*/src/lib.rs` (the `rex:skeleton` line), `rx port import`,
  `kernel/*/BUILD.bazel` (`crate_edition`)

## Decision

A crate of F comes across in two passes, and the first is not optional.

**The dialect.** F's sources are brought in as Rust in Rattle's Rust dialect:
`.rs` files, which Rattle proves memory-safe and asks no contract of. The
crate builds, its unit tests pass, and nothing else is asked of it yet.

**The contracts.** Only then are `requires` and `ensures` written, in AnTT,
beside the code in `specs/` and `proofs/`, starting with what F already proved
under Kani and Verus and with the invariants F's RFCs name in prose.

A source file that still begins with the `rex:skeleton` line is a slot and is
replaced by `rx port import <crate> -write`. A file without it is a port in
progress and is never overwritten.

## Context

A port that must prove as it translates stalls on its first proof, and a stall
in the first crate is the end of the port. The dialect lets a crate be *wrong
the way Rust is wrong* — a logic error, a missing bound — while never being
wrong the way C is: that much Rattle proves about dialect code with no help
from the author. That is already more than F had outside the three crates it
checked, and it is checkable the day a compiler exists.

The second pass is where the language is asked for what F's checkers gave:
F's `kernel/proofs`, `ring/proofs` and `abi/proofs` are not ported as harnesses
(RFC 0006); what they proved becomes a contract on the dialect code.

How far each twin is, is in `port/map.toml`, in one word: `skeleton`, then
`imported` when F's files are in, `builds`, `proved` when its verdict passes
with contracts, `contracted`. The map says the truth about a crate on the day
the question is asked, and `rx port status` prints it.

## Consequences

Every crate is walked twice, and the first walk is mostly mechanical. The
second walk is where the work is, and it can be done a function at a time,
because a contract on one function does not wait for its neighbours.

The route a crate takes depends on what it holds (F's classes, kept):

- **A**, safe `no_std` Rust: the dialect, then contracts. Thirteen libraries
  and eleven components.
- **B**, `unsafe` that needs no privilege (`ring`): the dialect cannot express
  it; `unsafe` stays, and in Rattle it is verified, so each use carries a hand
  proof. This is the first place the language is asked to do what F's checkers
  could not.
- **C**, privileged (`abi`'s one `syscall`, the frame's `arch/x86_64`): the
  trusted entry layer, outside every verdict (RFC 0003), until the bare target
  exists (RFC 0007).

A host program (`host/`) is a program with an operating system and may use
what a program may, with an entry in `tools/policy/determinism.toml` for each
exception to the determinism rule.

## What would reverse this

The day the dialect refuses something the class-A crates use on nearly every
page — a form of generic, a recursion, an `async` — so that the import is not
mostly mechanical, the route is decided per construct rather than per crate,
and `port/map.toml` gains a row for each. The principle stays: a crate builds
before it is asked to prove.

The day Rattle's Rust dialect changes what memory safety it proves for `.rs`
files, this record's first promise is the one to re-read.

**Read 2026-12-20, with seven crates across:** the prediction held — the
first five libraries crossed with a handful of mechanical adjustments each
(the crate-name renames, `alloc` as `std`, the `Debug` imports), and the
first crate that needed proofs, `abi`, stalled exactly where this record
said it would, at its raw-pointer statements. The adjustments proved
mechanical enough to automate: `rx port import` makes them at import time,
from the map. The principle — a crate builds before it is asked to prove —
is what let `env`, `hash`, `interface` and `text` land while `abi` waits.
