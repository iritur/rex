# The development container

Everything `tools/toolchain/pin.toml` names, in one image: Bazelisk at the
pinned version and sum, the pinned Go beside the one Bazel fetches itself, a C
compiler, QEMU, and the pinned nightly Rust with its musl target — the last
being what `bootstrap.sh`'s stage 0 is built with, and nothing rex compiles
with.

The Rattle checkout is not in the image. It is pinned by commit and resolved
by path (`MODULE.bazel`, `docs/rfc/0004`), so the container expects it beside
this repository on the host, at `../rattle/rattle`, and mounts it at the same
relative place. A host without it fails the container at start-up with a mount
error, which is the honest version of `rx doctor`'s first missing row.

## What this container deliberately does not do

It does **not** run `bootstrap.sh`. The bootstrap builds the Rattle compiler
from AnTT in five stages and takes **four to six hours on twelve cores with
32 GiB**; a container on a laptop has neither the cores nor the memory, and
starting it is the owner's call, not a container's (AGENTS.md rule 11). Run
`bazel run //tools/rx/cmd/rx -- doctor` inside the container: it says, row by
row, what this machine has, what it is missing, and what each absence blocks.
The bootstrap, when someone decides to start it, is:

```
cd /workspaces/rattle/rattle && ./bootstrap.sh
bazel run //tools/rx/cmd/rx -- doctor            # what it says now
bazel run //tools/rx/cmd/rx -- doctor --record   # writes tools/toolchain/rattle.lock
bazel test //tools/smoke:smoke                    # the toolchain's proof
```

## Honesty about the pins

The image pins what it downloads by SHA-256: Bazelisk and Go. Two things are
pinned by name and not by sum, and both are stated rather than hidden: the
Ubuntu base image and rustup's fetches. The compiler's bytes are pinned by
`tools/toolchain/rattle.lock` once a bootstrap has produced one, and every
number and proof is recorded against that sum — which is the pin that
actually defends a measurement.
