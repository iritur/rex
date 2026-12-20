# RFC 0009: A registry number belongs to the tree that reached main first

- Status: accepted
- Date: 2026-12-19
- Affects: `docs/rfc/`, `records/claims/`, `records/intent/`, `TODO.md`,
  `rx lint registries`, `rx lint exits`, `docs/sdlc.md`

## Decision

Three registries are numbered, and a number is never reused: RFCs
(`docs/rfc/NNNN-words.md`), claims (`records/claims/NNNN-words.toml`) and
intents (`records/intent/NNNN-words/`). A task's ID in `TODO.md` is in the same
case (`X0-B01` means the same thing forever).

An entry's number is taken when the entry reaches the tree, not when it is
drafted, and two entries never share one. A dropped task is not deleted: it is
marked `[~]` with a one-line reason and stays where it was, because the reason
is the useful part. A task that is *owed* rather than dropped carries the same
mark and keeps its clause in `docs/TECHNICAL-DEBT.md`; the reason says which,
and `rx lint debt` keeps the register and the list from drifting apart.

A citation names an entry. `rx lint registries` reads every `RFC NNNN` in the
tree's prose and fails on one that numbers nothing. A decision of F's is cited
as `F's RFC NNNN` and is not rex's to check.

## Context

This is F's rule (F's RFC 0089), learned after two of its files were renamed
and a heading that pre-committed to numbers had to be un-committed. rex
inherits it with the registries empty, which is the only moment it is free to
get it right.

The alternative — renumbering to keep the list tidy — makes every citation in
every prose document a guess. F's claims are cited by number across its
evidence; rex keeps their numbers when it inherits them so that a reader with
both trees open is not reading two numbering schemes.

## Consequences

A number is a durable name, so prose can cite one and a check can verify it.
The check is why the rule is a rule and not a convention: a citation that
names nothing is a finding, not a silence.

Numbers in the registries have gaps as work is dropped, and the gaps are
information.

`records/` holds the registries rather than the root, where F keeps them: the
root has seven directories (RFC 0001), and a registry is a record.

## What would reverse this

The day the registries are generated rather than hand-numbered — a tool that
assigns the next number as part of a commit — this record's second paragraph
is a tool's behaviour and no longer a rule for authors. The first paragraph,
that a number is never reused, does not reverse.

**Read 2026-12-20:** the check held the tree all night — nine RFCs accepted
without a number collision, the claims inherited under F's numbering, and
every F's-RFC citation distinguished from rex's own.
