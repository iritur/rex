---
id: 0002
status: shipped      # draft | accepted | withdrawn | shipped
originator:          # the project's owner, in conversation
todo:
---

# Dev scripting: Mojo or Go, then the Starlark question

## Problem

The user asked, across three messages, kept as they were said:

> all dev scripting should be made on mojo or go language (choose the best
> fitting)

then, on being told Bazel's own scripting language was in the picture:

> If starlark is sufficient - remove go language from dev tools list

and then, on the answer to that:

> ok, keep Go fro everything that not covered by starlark and build system

The third message is the decision: Starlark where it suffices, Go for what it
cannot cover, and nothing else.

## Proposed outcome

A rule a person can hold in their head and a tree that contains no script in
any third language: **if it needs the contents of a file it is Go, in `rx`; if
it needs the dependency graph it is Starlark, in a BUILD file; nothing is
Bash or Python.**

## Affected users and systems

Every tool and check in the tree. The rule's record is `docs/rfc/0002`; its
home is `tools/bazel/` (Starlark) and `tools/rx/` (Go).

## Constraints

- Mojo was set aside without a trial: nothing in the toolchain uses it, and a
  third language to build one tool would have been a cost with nothing bought.
  Recorded here because "we did not consider it" and "we considered and set it
  aside" look identical a year later.
- Starlark cannot read a file's contents while a BUILD file loads — no
  regular expressions, no TOML, no YAML — which is the whole of why Go stays.

## Open questions

None. The question the third message answered was the right one, and it is
recorded as `docs/rfc/0002` with what would reverse it.
