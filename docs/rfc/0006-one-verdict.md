# RFC 0006: One verdict replaces Kani and Verus

- Status: accepted
- Date: 2026-12-19
- Affects: `kernel/ring/`, `kernel/abi/`, `kernel/frame/` (what `proofs/` holds),
  the registry row `lint-proofs` (superseded)

## Decision

F's three checker crates — `kernel/proofs`, `ring/proofs`, `abi/proofs` — are
not ported. Their toolchains are not installed. A proof in rex is a contract in
AnTT written beside the code it is about, in the crate's own `specs/` and
`proofs/`, and the verdict is the build: `bazel test //...` proves every crate
on every run, or the run fails.

Nothing is checked by a harness that compiles the code a second time under a
second compiler. There is one compiler, and it carries the proof to the bytes.

## Context

F proved three crates, each by a tool with a toolchain of its own: Verus for
the frame's watermark, Kani for a capability file (`kernel/src/cap.rs`), and
the admission arithmetic F's RFC 0050 put in `abi`. F's root `Cargo.toml` says
what that cost in its own words: a checker's crate is excluded from the
workspace because a verification tool's toolchain is the tool's business, and
a fourth directory that differed only in what it linked would have been the
moment to ask whether the shared half wanted a name.

Rattle removes the second toolchain rather than moving it. Its proof assistant
is the language's, its backend is verified from MIR to bytes, and `unsafe` is
not a hole in the proof but a claim that must be discharged by a hand proof in
separation logic. That last fact is the one this port turns on: `ring`'s
sixty-eight uses of `unsafe`, which F could only confine, can be *proved*.

## Consequences

A proof is part of the crate it is about and is reviewed with it. There is no
directory that differs only in what it links.

A proof that will not go through is not a proof that is skipped: the rule
`proved = False` is refused outside the trusted base (RFC 0003). The answer is
a weaker claim, or an open goal named in `docs/TECHNICAL-DEBT.md` with the task
that owes it.

The check F called `lint-proofs` has nothing left to count, and is listed as
superseded rather than removed, so that a reader of `rx lint` sees what became
of it.

The compiler's budget is now the proof's budget. A proof F's checker accepted
in a minute may cost Rattle more fuel than a dev build has, and the build says
so in its own words rather than hanging.

## What would reverse this

The day a proof F had cannot be carried within the build's budget on any
machine this project can reach, that proof is an open goal and a task owes it.
That is a debt, not a reversal: nothing brings a second compiler back.

The day Rattle's verdict is shown wrong about a program — a proof accepted of a
false claim — the language is the fault, the tree stops at the last compiler it
trusted (`tools/toolchain/rattle.lock`), and this record is not what changes.

**Read 2026-12-20, on abi's first theorem:** the verdict refused the crate's
raw-pointer statements instead of waving them through — the refusal that
F's checker crates, each with a toolchain of its own, could never have made
about code this size. The night's evidence is a refusal, which is what this
record promised the verdict would be.
