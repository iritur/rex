# RFC 0003: The trusted base is a registry, and every rule reads it

- Status: accepted
- Date: 2026-12-19
- Affects: `tools/policy/trusted.bzl`, `tools/bazel/crates.bzl`,
  `kernel/entry/`, `rx lint frame`, `docs/THREAT-MODEL.md`

## Decision

`tools/policy/trusted.bzl` lists the packages whose code a verdict does not
cover. Every rule that declares a crate of rex is a wrapper
(`rx_library`, `rx_binary`, `rx_test`) that reads that file **while the BUILD
file loads** and refuses, outside the base, anything that escapes a verdict:
`proved = False`, an `unproved` module, an `axioms` list, or foreign code by
`cc_deps` or `rust_deps`. Inside the base those are allowed; an axiom is
allowed there only if the base lists it, as everywhere else.

To widen the base is an RFC. It is never a diff to the file alone.

Today the base is one package, `//kernel/entry`, and it lists no axiom and no
foreign crate.

**Read 2026-12-20, after abi came across:** the registry worked as designed —
`abi`'s theorem refuses its raw-pointer statements, and the escape hatches
(`proved = False`, `unproved`) stayed closed outside the base, exactly as
this record's rules say. The first owed proofs are the base's own boundary
arriving early.

## Context

A proof about a program is a statement about every instruction it runs. The
instructions Rattle cannot express today are the privileged ones and the entry
stubs: boot entry, interrupt entry and exit, context switch, port and
model-specific register access. They exist, they run, and no verdict covers
them, so they are trusted, and trust that is scattered is trust nobody can
audit.

F reached for the same standing with `unsafe_code = "forbid"` at its workspace
root: a rule kept by a lint somebody has to run is a rule somebody forgets to
run. A rule that refuses at load time cannot be built around, by anybody, for
any target.

The base may hold code no verdict covers; it may not assume what it likes. So
the first version of this rule, which let the base use any axiom, was wrong,
and the test that showed it (`tools/bazel/crates_test.bzl`, "an unlisted
axiom") is what changed it. One false axiom voids every guarantee, including
memory safety, wherever it is assumed.

## Consequences

An escape cannot be declared. A crate that needs one is a crate whose claim is
weaker than was hoped, and the answer is a weaker claim or an open goal.

The base is one file a reader can audit in a minute, and `rx lint frame` holds
the source tree to it for what a BUILD file cannot see: an `asm fn` written
inside a source file, a `#[link]` attribute, a foreign interface.

What a BUILD file cannot see, a test can: the boot tests under `kernel/entry`
are the evidence that the trusted code does what it says.

## What would reverse this

The day Rattle's logic can state the privileged instructions and the link that
binds them (RFC 0007, the third step), the base shrinks to what the logic
still cannot state, and this record's table is shorter.

The day something outside a package must be trusted — the compiler, the build
itself, the emulator — it is already: that trust is the threat model's, written
down in `docs/THREAT-MODEL.md`, and it does not belong in this file.
