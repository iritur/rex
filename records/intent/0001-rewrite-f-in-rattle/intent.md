---
id: 0001
status: accepted     # draft | accepted | withdrawn | shipped
originator:          # the project's owner, in conversation
todo:                # the whole of TODO.md is this intent's task list; TODO.md names this intent back
---

# Rewrite F wholly in Rattle

## Problem

The user asked for the rewrite that this repository is. Their words, kept as
they were said:

> I want to fully rewrite F project with all it's features in a new language
> with all of its geatest features implemented

Two things were not settled by the sentence and had to be asked or decided
after it: which language, and what "all of its greatest features" means when
the new language cannot yet do what the old one's checkers did.

## Proposed outcome

The F operating system — every crate, every property, every claim — rewritten
in Rattle, with the properties F could only check carried as proofs where
Rattle can state them. Observable: this repository, its tree of checks green,
and eventually an image that boots from Rattle code.

## Affected users and systems

Everything. The map from F's crates to rex's is `port/map.toml`; the route per
crate and the reasons are `docs/rfc/0005`; the epochs that sequence the work
are `TODO.md`.

## Constraints

- The language is Rattle, chosen for its proofs being carried to the bytes;
  the request's "raffle" is this language — nothing on the machine is called
  raffle, and Rattle is the only new language present.
- "All of its greatest features" is bounded by what the language can express:
  where Rattle cannot state something (the privileged instructions, today), it
  is the trusted base and is registered as such (`docs/rfc/0003`), not dropped.
- F itself is not modified. It stays checked out beside this repository, as
  the source the port reads and the fixture its parsers test against.

## Open questions

Answered by deciding, and recorded in the RFCs: the scripting language
(`records/intent/0002-dev-scripting/`), the dialect-first route
(`docs/rfc/0005`), and what the word "boots" may name before the freestanding
target exists (`docs/rfc/0007`). Still open: none that block the first
epoch — the compiler's bootstrap is the user's call to start, not a question
to answer.
