# Licensing

## This tree

Everything in this tree that is ours is licensed under either the Apache
License, Version 2.0 (`LICENSE-APACHE.txt`) or the MIT licence
(`LICENSE-MIT.txt`), at the recipient's choice: `Apache-2.0 OR MIT`. Every
file says so in its first line, behind its own comment leader, and
`rx lint licensing` holds the tree to it.

## What is imported keeps the licence it came with

Code brought in from elsewhere is not relicensed by being here. It keeps the
header it arrived with, its origin is recorded in `NOTICE.md`, and the lint
expects *that* header there instead of ours:

- `tools/smoke/` is Rattle's own test programs (`tests/programs/separate/{a,b,c}`
  at commit `3237c1496`), changed in one way only: the crates' names. They are
  Apache-2.0, Copyright 2026 Anthropic PBC, and they are not ours to relicense.
- `tools/rx/internal/registries/testdata/` holds two claim files of F, byte
  for byte, as fixtures for the parser. They are F's, under the same
  `Apache-2.0 OR MIT`.

## The licence boundary is the isolation boundary

F's rule (its RFC 0003), kept: code under a licence that is not ours is
reachable from the permissive tree only over a ring, never by a link and never
by a path. `rx lint licensing` fails on a source file outside `tools/` and
`third_party/` that names a path into `third_party/`.

rex has no `third_party/` today. The rule is in force before the first import,
because it is free to get right now and expensive afterwards: the day a
driver for a device whose specification is under a reciprocal licence is
wanted, the answer is a component that is linked by nobody and reached over a
ring — and that answer has to already be the rule.

## What a binary owes

A program built with Rattle links Rattle's library, which is Apache-2.0 and
carries a notice of its own (Rattle's `NOTICE`). An image this project
distributes ships that notice, and `NOTICE.md` here says where each thing came
from. No image is distributed today (`RELEASING.md`).
