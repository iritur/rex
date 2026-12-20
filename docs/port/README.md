# The port

How F becomes rex. The map itself is `port/map.toml`; these pages are how to
read it and how to do the work it describes.

- **[porting.md](porting.md)** — how one crate comes across, step by step,
  from `rx port scan` to a closed task.
- **[contracts.md](contracts.md)** — what F proved and what its RFCs state,
  as the queue the contract work draws from (`X2-D01`).
- **[freestanding.md](freestanding.md)** — what stands between Rattle's one
  target and a machine, where each thing lives in Rattle, and the three steps
  that cross it.
- **[policy-map.md](policy-map.md)** — what became of each of F's checks.
- **[rattle-notes.md](rattle-notes.md)** — the first investigation of Rattle,
  made before anything was decided; kept as it was written.

The decisions behind all of these are in `docs/rfc/`: RFC 0001 (names and
layers), RFC 0005 (the dialect first), RFC 0006 (one verdict), RFC 0007 (bare
metal in three steps).

The state of the port in one paragraph: **every class-A kernel library is
across** — twelve of the twenty-seven twins at `builds`, X1-B01 closed
2026-12-20; the components, the ring, the frame and the hosts follow. The
truth of the moment is `docs/TESTING-STATUS.md`; this paragraph says only the
shape.
