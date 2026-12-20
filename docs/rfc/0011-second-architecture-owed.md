# RFC 0011: A second architecture is owed, not forbidden

- Status: accepted
- Date: 2026-12-19
- Affects: `docs/TECHNICAL-DEBT.md`, the registry row `lint-arch-tests`
  (superseded), `tools/toolchain/pin.toml` (`[machine]`)

## Decision

rex is written for one processor, x86-64, because Rattle proves for one. F's
check that every arch-specific test runs under both architectures (`lint-arch-tests`)
is listed as superseded, with the reason, and comes back the day there is a
second architecture to run under. It is not deleted.

The debt is recorded: `docs/TECHNICAL-DEBT.md` holds a row saying that the
second architecture F keeps (the one its floats rule and its arch tests are
about) does not exist here, who could pay it, and what paying it is.

## Context

F holds itself to two architectures because a rule that is true on one is a
habit: the determinism list's floats are on it because two processors need not
agree bit for bit, and a check that compiles nothing for a second target
proves nothing about it.

Rattle's logic states one target and its compiler emits for one. Nothing in
rex can change that, and pretending to check it would be a green row bought
with an empty test — the same failure as a walker that forgot a directory.

## Consequences

Every sentence in this tree that says "the machine" means x86-64 under QEMU,
and says so where it matters.

The floats row of the determinism list (RFC 0008) is kept for a reason that is
today hypothetical and tomorrow's first bug.

A `cfg` for another architecture in ported code is caught by nothing today.
That is a gap this record names rather than denies; the check that closes it
is the one that comes back with the second architecture.

## What would reverse this

The day Rattle's logic gains a second target table and its compiler emits for
it, `lint-arch-tests` is written, the debt row is paid, and this record is
superseded by whichever one decides what the second architecture is.

**Read 2026-12-20:** unchanged — text's Unicode tables crossed under one
architecture without a single arch-specific branch, which is either the
debt being cheap or the proof it is real; the row stays until a second
target says which.
