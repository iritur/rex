---
name: porting-a-crate
description: The route a crate of F takes across the port — dialect first, contracts after — and what rx port import does and refuses. Use when starting a port, running rx port import, deciding where a crate's code goes, or wondering why a port stopped at skeleton.
---

# Porting a crate

The route per crate is in `port/map.toml` and the decision behind it is
`docs/rfc/0005`. The short form: **the dialect first, contracts after, and the
first pass is not optional.**

## The routes

- **dialect** — class A, safe `no_std` Rust: comes across as `.rs` in Rattle's
  Rust dialect, which proves memory safety and asks no contract. Builds, tests
  pass, nothing else is asked yet.
- **rattle** — `kernel/ring` alone: its `unsafe` needs no privilege, and in
  Rattle it is *verified* — each use carries a hand proof in separation logic.
  The proofs are the work; price one before assuming all sixty-eight.
- **entry** — `kernel/abi`'s one `syscall` and the frame's `arch/x86_64`: the
  trusted entry layer, outside every verdict, registered in
  `tools/policy/trusted.bzl`. Widening that list is an RFC, never a diff.
- **host** — `bench` and `sim`: programs of the build machine. They may take
  the time and use floats, one entry in `tools/policy/determinism.toml`
  each, with its reason.

## The mechanics

`rx port import <crate>` says what it would bring; `-write` does it. The line
that makes it safe to re-run:

> A source file that still begins with the `rex:skeleton` line is a slot and is
> replaced by the import. A file without it is a port in progress and is never
> overwritten.

So: start with `rx port import <crate>` (no `-write`), read the plan, then
write. When the import lands, the map moves in the same commit:
`skeleton` → `imported` → `builds` → `proved` → `contracted` (`rx port status`
prints where each twin is).

## What the import is not

It is not done when the files are copied. A twin is `imported`, and the epoch's
exit wants `builds`: compiling is where the dialect's refusals surface —
arithmetic that can overflow, `copy_from_slice` and friends that Rattle's
library does not have (write the index loop), types that are linear unless
they derive `Drop`. `rattle_notes.md` and `docs/port/` carry the full list;
`rx port scan <crate>` shows where F's own code will hit it.

## Contracts

Nothing in the first pass. The contracts come second, from the inventory of
what F proved under Kani and Verus and what its RFCs name — written before the
port starts, because reconstructing it afterwards means guessing which
sentences were load-bearing.
