# The smoke crate

The first thing to build after the toolchain, and the last thing to blame.
`a`, `b` and `c` are Rattle's own `tests/programs/separate/{a,b,c}` at commit
`3237c1496`, copied whole and changed in one way only: the crates are named
`rx_smoke_a`, `rx_smoke_b` and `rx_smoke_c`. Their proofs are theirs, so if
this builds in Rattle's tree and not here, the fault is in this tree's build
and not in a proof anybody wrote here.

```
bazel test //tools/smoke:smoke
```

It is tagged `manual`, so `bazel test //...` leaves it out: the rest of the
tree's tests need no Rattle compiler, and this one is nothing else. `rx doctor`
says whether the machine can run it.

Between them they use what every crate of rex will: a trait with a ghost
member, generics that are proved once and compiled once, `async`, a recursive
type whose drop has to end, contracts that pass from crate to crate, and a
`main` whose verdict is its contract: the program ends with status 42.

They are Apache-2.0, Copyright 2026 Anthropic PBC, as their headers say, and
they are not this tree's to relicense. `NOTICE.md` records where they came
from.
