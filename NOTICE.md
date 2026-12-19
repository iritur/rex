# NOTICE

Where everything in this tree came from that is not written here. This tree is
`Apache-2.0 OR MIT` (`LICENSING.md`); what follows keeps the licence it
arrived with.

## Rattle

The language, its rules, its standard library and its compiler are a build
dependency, not a part of this tree: `MODULE.bazel` resolves it by path and
`tools/toolchain/pin.toml` pins it by commit.

| what                      | where                     | licence                      |
|---------------------------|---------------------------|------------------------------|
| `tools/smoke/a`, `b`, `c` | Rattle's `tests/programs/separate/{a,b,c}` at `3237c1496bb7566637d2bacf51c67d8c984d4e56` | Apache-2.0, Copyright 2026 Anthropic PBC |
| `.zcode/skills/antt`, `rattle` | Rattle's `skills/antt` and `skills/rattle` (five files), at the same commit, unmodified | Apache-2.0, Copyright 2026 Anthropic PBC |
| `kernel/text/src/*_break.rs`, `general_category.rs`, `east_asian_width.rs`, `extended_pictographic.rs`, `bidi_brackets.rs`, `indic_conjunct_break.rs` | generated from Unicode's data files by F's `cargo xtask unicode`, at the pinned F tree | (Apache-2.0 OR MIT) AND Unicode-3.0 — the Unicode data's own terms; `Do not edit`, regenerate from the source data |

The smoke crates were copied whole and changed in one way: `Rattle.a.` became
`Rattle.rx_smoke_a.`, and so for `b` and `c`, with the `use` lines that name
them. Their proofs are theirs. If they build in Rattle's tree and not here,
the fault is in this tree's build and not in a proof anybody wrote here.

A program built with Rattle links Rattle's library, which is Apache-2.0 and
carries `NOTICE` of its own — a long one, because the library adapts the work
of several projects. An image this project distributes ships that notice with
it. None is distributed today.

## F

`tools/rx/internal/registries/testdata/0001-ring-submit-latency.toml` and
`0003-boot-to-m0.toml` are F's claim files, byte for byte, used as fixtures
for the parser. They are `Apache-2.0 OR MIT`, as F is. The claims in
`records/claims/` are F's claims converted to this tree's form and inherited,
unmeasured; `records/claims/README.md` says what that means.

The process this tree runs on — the task list with its exits, the intents,
the claims registry, the registries rule — is F's process, and its reasons are
F's; where one of F's records is behind a rule here, the rule says
`F's RFC NNNN`.

## Go

`github.com/BurntSushi/toml` and `gopkg.in/yaml.v3` are modules of the Go
tool under `tools/rx`, fetched by Bazel and checked by `go.sum`. They are not
linked into anything that boots.
