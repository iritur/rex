---
name: rattle-what-it-refuses
description: What the Rattle language does not have today — no freestanding target, no asm! in the way a kernel needs, no static mut, no volatile, and what it offers instead. Use when porting code that will not express, when a build refuses something F's code did freely, or before promising a boot.
---

# What Rattle refuses, and what it offers instead

Everything here is from `rattle_notes.md` (also `docs/port/rattle-notes.md`),
which quotes the Rattle checkout at the pinned commit. When this skill and a
compiler error disagree, the compiler is right and this file is stale.

## The one refusal that shapes the whole port

**There is one target, `x86_64-linux`: a Linux process.** No freestanding
target exists. The kernel does not boot from Rattle code until the freestanding
target exists (`docs/rfc/0007`), and no sentence in the tree may say "boots"
before it does. This is work in Rattle's tree, not ours — `TODO.md` X3-B01
carries it, owed.

## What the language does not have

No `asm!`, no `core::arch`, no `include_bytes!`, no `static mut`, no `union`,
no `repr(packed)`, no `read_volatile`, no `GlobalAlloc`, no `#[link]`, no
`extern "system"`, no procedural macros, no build scripts, no package manager.
An `asm fn` exists but computes only on its arguments, has no privileged
instruction, no `push` or `pop`, one calling convention — and no verdict covers
a program with a signal handler. There is no verified way to write an interrupt
entry or a context switch in it today. That is what `kernel/entry` is for, and
why it is the trusted base.

Also: `copy_from_slice`, `fill`, `as_chunks` do not exist in the library —
write the explicit index loop.

## What it adds that Rust does not

- **Linear types.** A struct, enum, type parameter, closure parameter or `dyn`
  cannot go out of scope unless it is `Drop` or `Copy`. Write
  `#[derive(Drop)]`.
- **Arithmetic refuses.** `+ - *` must not overflow; `/ %` need a non-zero
  divisor; shifts and indexing need to be in range; `as` must fit — and none
  is checked at run time. Use `wrapping_add` and friends for wrapping.
- **No unwinding.** A panic kills the process (`SIGILL`).
- **Iterator chains, `&mut`-capturing closures, `dyn`, `Cell` and match guards
  are hard to prove things about.** Prefer `for` loops, generics, `&mut`,
  plain match arms.
- **The dialect** (a `.rs` file) gives memory-safety proofs with no contracts
  — the port's first pass. Contracts (`requires`/`ensures`, AnTT) come after,
  and proofs live in the crate's `specs/` and `proofs/`.

## The habits that bite

`println!` needs `#[unconfined]`. A name in a clause's pattern binds a
variable. "Never get a pass by weakening a contract, strengthening a
`requires`, or adding `proved = False`, `unproved` or `axioms`, unless you were
asked to" — in rex, the build refuses those outside the trusted base anyway
(`docs/rfc/0003`), and the answer is a weaker claim or an open goal, never an
escape.

## If code cannot express

Do not reach for a workaround that hides the construct. The order is: the
entry layer (if it is genuinely privileged, with an RFC to widen the base), a
rewrite in forms Rattle proves well, or a task recording what the port is
waiting for. Silencing a check is never on the list.
