# Skills

What a ZCode session can load here, and where each came from.

| skill | for | from |
|---|---|---|
| `rattle` | writing and proving Rattle programs: the `.dev` loop, invariants, answering goals, what Rust habits fail | Rattle's `skills/rattle`, verbatim |
| `antt` | AnTT itself: syntax, tactics, the two kinds of ℕ, common errors | Rattle's `skills/antt`, verbatim |

Both are Apache-2.0, Copyright 2026 Anthropic PBC (`NOTICE.md`), and are kept
byte-identical to Rattle's at the commit `tools/toolchain/pin.toml` pins. Do
not edit them here; a fix belongs upstream, and the next pin bump brings it.

## What rex adds to them

The skills' paths start at **Rattle's repository root**, which holds `rattle/`
and `antt/`. In this tree that root is the sibling checkout
`../rattle` — the module `MODULE.bazel` resolves is `../rattle/rattle`, one
level inside it. Substitute that root wherever a skill says `rattle/…` or
`antt/…` (`rg -L` works there; `rg` follows the links that folder is full of).

Two of this tree's rules sit over the skills and win where they differ:

- A crate of rex is declared with **`rx_library` / `rx_binary` / `rx_test`**
  (`//tools/bazel:crates.bzl`), not `rattle_library` directly — the wrappers
  carry the load-time policy of RFC 0003 and the layer rule of RFC 0001. The
  skill's BUILD examples translate one line: same attributes, different rule
  name, `rx_` on the crate name.
- **`proved = False`, `unproved`, `axioms` and foreign code are refused
  outside the trusted base**, which is one more reason the skill's advice —
  "never get a pass by weakening a contract" — is not negotiable here.

`../.claude/skills/` holds this tree's own skills (the port, the refusals,
finishing a session); this folder holds the language's. Nothing overlaps.
