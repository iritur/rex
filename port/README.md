# The map

`map.toml` is the map from F to rex: one row per crate of F's workspace,
saying which rex crates are its twin, how it is ported, and how far the twin
is. It is a registry, read by `rx port` and by nothing that builds: a crate's
edges are its BUILD file's, and the map only says how far each twin has come.

```toml
[[crate]]
f      = "ring"        # the crate's directory in F, as F's members list names it
rex    = ["rx_ring"]   # the rex crates that are its twin
route  = "rattle"      # dialect | rattle | entry | host | replaced | deferred
status = "skeleton"    # skeleton | imported | builds | proved | contracted
note   = "…"           # what is unusual about it, when something is
```

## Route

How the crate is ported, from what it holds (RFC 0005):

| route      | for                                           |
|------------|-----------------------------------------------|
| `dialect`  | safe `no_std` Rust: Rust in Rattle's dialect first, contracts after |
| `rattle`   | `unsafe` that needs no privilege: it stays, each use with a hand proof |
| `entry`    | a privileged instruction: the trusted entry layer, `kernel/entry/` |
| `host`     | a program that runs on the build machine      |
| `replaced` | not ported: something else does its job       |
| `deferred` | a decision postponed, with the reason in `note` |

`route` is decided by what a scan of the crate finds, and `rx port map` shows
the two side by side. `tools/rx/internal/port` has `RouteFor`, which is what a
class asks for; the file says what was decided, and the two are held together
by a test against the real F when it is checked out.

## Status

How far the twin is, in one word, and never ahead of the truth:

- `skeleton` — the slot: a BUILD file with F's edges and a `rex:skeleton` file.
- `imported` — F's sources are in (`rx port import <crate> -write`).
- `builds` — `bazel build //<layer>/<crate>:rx_<crate>` succeeds, as the dialect.
- `proved` — its verdict passes with `unsafe` proofs where it has them.
- `contracted` — its verdict passes with the contracts of the second pass.

A twin that has gone backwards moves its status backwards in the same commit.

## Keeping it true

- `rx port status` prints, per row, how many of F's files the twin holds and
  how many have moved on.
- `rx port map` prints the gaps: an F crate with no row, a row for an F crate
  that does not exist, a twin that is not in rex.
- A row's `status` changes in the commit that made it true. A row that says
  `builds` about a crate that does not build is the kind of sentence this tree
  exists not to write.
