---
id: 0001
status: agreed       # draft | agreed | superseded
reviewed_by:         # the project's owner, on 2026-12-19
skills:              # porting-a-crate, rattle-what-it-refuses
---

# Spec: rewrite F wholly in Rattle

One paragraph restating the intent: rex is F rewritten whole in Rattle —
twenty-seven crates in three layers, every property F checked carried as a
contract Rattle proves, every claim F published inherited as a target
(`records/claims/`), and nothing claimed that the tree cannot demonstrate.

## Behaviour

The observable is incremental and named in `TODO.md`: the tree checks itself
(X0); every class-A crate builds in the dialect (X1); the contracts hold
(X2); an image links and boots, unproved (X3); the trusted base shrinks (X4);
then F's own epochs E1 onward, taken apart for Rattle at each `X<n>-00`.

## Policy applied

- The determinism rule is inherited whole with one door
  (`tools/policy/determinism.toml`, `docs/rfc/0008`) — the claims can only be
  inherited at all because F's runs were repeatable.
- Nothing escapes a verdict outside `tools/policy/trusted.bzl`
  (`docs/rfc/0003`); the privileged code F carried as `unsafe` is the entry
  layer and is registered, not hidden.
- The wire format keeps F's shapes, because F's claims and proofs are
  statements about those shapes.

## Not in scope

Porting F's `xtask` — Bazel and `rx` do its job (`port/map.toml`, route
`replaced`). Porting F's shell scripts under `ops/` — rex carries no shell.
Porting F's checker harnesses — one verdict replaces Kani and Verus
(`docs/rfc/0006`).

## Evidence

`bazel test //...` green with the checks as tests; `rx port status` reporting
each twin's true stage; the claims' statuses moving only when a rex workload
has run on a machine that can defend the number.

## Risks and reversal

The whole-project risk is named in `docs/TECHNICAL-DEBT.md` row 5: if a single
hand proof for `ring`'s `unsafe` costs more than porting a crate, the rattle
route is re-read before it is walked twenty times. That re-read is an RFC, and
the intent's own sentence — *all of its greatest features* — is what the RFC
would have to re-interpret, not silently narrow.
