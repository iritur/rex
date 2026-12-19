---
id: 0001
status: done         # draft | in-progress | done | abandoned
spec: ./spec.md
---

# Plan: rewrite F wholly in Rattle

The plan for a whole-project intent is not a file list — it is the sequence of
epochs and the two documents the rest of the work reads. The per-change plans
live in each intent's own directory, from `0002` on.

## Files

```
TODO.md               the epochs and the dependency graph; this intent's task list
port/map.toml         the row per crate of F, its route and its stage
docs/rfc/0001..0011   the decisions the work is built to
records/claims/       the targets inherited from F, unmeasured
```

## Order

1. The tree checks itself before anything is ported, because a port into a
   tree that cannot catch its own mistakes is a port into silence (X0).
2. The compiler, because every sentence after it is prose until it exists
   (X0-B08 — owed, and the owner's call to start).
3. The class-A crates in dependency order, dialect first (X1, X2).
4. The machine (X3, X4), then F's own epochs in their order (X5 on).

## Proof

```
bazel test //...
rx port status
rx todo
```

## Risks

The ordering risk is the one F's plan names for its own build: doing all of
`B` and none of `P`. The movements in `TODO.md` exist so that the imbalance is
visible in the file rather than discovered at a gate.
