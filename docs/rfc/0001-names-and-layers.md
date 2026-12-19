# RFC 0001: rex is named once, its crates are `rx_`, and its three directories are its layers

- Status: accepted
- Date: 2026-12-19
- Affects: every directory, `tools/bazel/crates.bzl` (`naming_problem`,
  `layer_of`, `dependency_problem`), `port/map.toml`, `rx port import`,
  `rx lint frame` (a source file in no layer is a finding), and the root
  `BUILD.bazel`'s docstring

## Decision

The project is **rex**, and **`rx`** is its short form: `rx` is the tool, and
every crate of the operating system is named `rx_<name>`, with underscores and
never a hyphen.

Code stands in exactly three directories, and which one a crate stands in is
the first word of its policy:

- `kernel/` is the frame and the libraries it links. `kernel/frame` is the
  frame (the twin of F's `kernel` crate); `kernel/entry` is the trusted entry
  layer (RFC 0003).
- `user/` is the components above the frame.
- `host/` is the programs that run on the build machine and never in the
  image: today `bench` and `sim`.

A crate's directory says what it may depend on, and the build refuses, where
the BUILD file loads, a crate that reaches above its layer:

| the crate stands in          | it may depend on                              |
|------------------------------|-----------------------------------------------|
| `kernel/<library>`           | kernel libraries, and Rattle's library        |
| `user/<component>`           | kernel libraries and components               |
| `kernel/frame`               | kernel libraries and components               |
| `host/<program>`             | anything above, the frame included            |

Nothing that boots names `host/`. A `.rs` or `.rt` file in none of the three
is a finding of `rx lint frame`, because no layer then says what it may depend
on. Rattle's own test programs under `tools/smoke/` are the exception, and they
are not the system's.

## Context

Rattle's crates are known to a program by name alone, and `core`, `alloc` and
`std` are Rattle's. A crate of ours called `abi` could be taken for a library
of the language's by a reader if never by the compiler; `rx_` in front of
every name makes that impossible at a glance, and `naming_problem` makes it
impossible at load time. A hyphen is not allowed in a Rattle crate's name, so
`virtio-blk` became `virtio_blk`.

F kept its twenty-seven crates as twenty-seven directories at its root. That
was asked to change, and three shapes were weighed: one folder (`src/` or
`crates/`), and this one. One folder is the smaller root and nothing else: a
list of crates says nothing about which may name which. By layer costs one
doubled word (`kernel/frame`) and buys a rule the build can read off a path
without being told anything.

The frame's exception is F's own design and is kept as it is: the frame links
the components it routes into being, for `routing` and never for `policy`
(F's RFC 0008). A frame that called a component's policy would have moved a
file and kept the decision.

## Consequences

The root has seven visible directories: `kernel`, `user`, `host`, `tools`,
`port`, `docs`, `records`. Everything else is a file.

A crate that changes layer is a directory move, which a review sees. A
dependency that should not exist cannot be declared, by anybody, for any
target, which is the standing F gave `unsafe_code = "forbid"`.

`kernel/frame` reads as a doubled word to whoever writes it most, and the
alternative, renaming the frame to something else, renames the thing the whole
project is named after.

## What would reverse this

The day a fourth kind of code exists that neither boots nor runs on the build
machine — a driver that runs on a device's own processor, say — the table
gains a row and the rule is re-read from four directories instead of three.

The day the frame no longer links the components (the reversal condition F's
RFC 0008 names: the routing page handed to the supervisor on its ring rather
than told in memory), the frame's exception goes with it, and the frame
depends on kernel libraries alone.

## Status

The three directories were chosen by the project's owner on 2026-12-19, from
the three shapes above.
