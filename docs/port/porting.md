# Porting a crate from F

How a crate of F becomes a crate of rex. The decisions are RFC 0005 (the
dialect first, contracts after) and RFC 0001 (names and layers); this is the
procedure, in the order a session runs it.

The example is `zone`, a library the frame links. A component under `user/`
differs only in its directory.

## 0. Before anything

A Rattle compiler has to exist on the machine, and nothing in this page can
run without one. `bazel run //tools/rx/cmd/rx -- doctor` says whether this is
that machine, and `bazel test //tools/smoke:smoke` says whether the toolchain
proves what it is asked to prove. If the smoke crates do not build, the fault
is the toolchain's and not the port's.

## 1. Look at what the crate holds

```
bazel run //tools/rx/cmd/rx -- port scan zone
```

This prints, for `zone`, its class and what it uses that Rattle refuses or
must prove: `unsafe`, `asm!`, `global_asm!`, `core::arch`, `static mut`,
`union`, `repr(packed)`, `extern "C"`, `#[link]`, volatile, `include_bytes!`,
`repr(C)`, floats, an unordered map, a layout assertion. With a crate named it
lists every hit with its line in F.

The class decides the route, and `port/map.toml` already says it for every
crate (`rx port map`):

| class | holds                            | route     |
|-------|----------------------------------|-----------|
| A     | safe `no_std` Rust               | `dialect` |
| B     | `unsafe` that needs no privilege | `rattle`  |
| C     | a privileged instruction         | `entry`   |

`zone` is class A. `ring` is B. `abi` and the frame are C.

## 2. The slot is already there

Every twin exists as a slot: `kernel/zone/BUILD.bazel`, with F's own
dependency edges already checked by `rx_library`, and `kernel/zone/src/lib.rs`,
a doc comment whose second line is `//! rex:skeleton`. That line is what
tells the importer that the file is a slot and not work in progress.

If the crate needs a new edge that F did not have, add it to the BUILD file;
`rx_library` refuses an edge that goes up a layer while the file loads.

## 3. Bring F's files in

```
bazel run //tools/rx/cmd/rx -- port import zone -write
bazel run //tools/rx/cmd/rx -- port status
```

`import` copies every file under F's `zone/src/` to `kernel/zone/src/` with
the same relative name, replacing the slot's `lib.rs`. Without `-write` it
says what it would do. It never overwrites a file that differs from F and does
not carry the `rex:skeleton` line: a port in progress is never clobbered.

`status` prints, per twin, how many of F's files it holds and how many have
moved on from F. A file that has moved on is *good*: it means the port is
happening.

Move the row's `status` in `port/map.toml` from `skeleton` to `imported`, in
the same commit.

## 4. Make it build, as the dialect

```
bazel build //kernel/zone:rx_zone
```

The files are `.rs`, which Rattle reads as its Rust dialect: memory safety is
proved and no contract is asked. What refuses, refuses in the compiler's own
words. What the dialect will not take, in the order met most often:

- **A construct Rattle does not have** (`static mut`, `union`, `repr(packed)`,
  volatile, `asm!`). The route says where it goes: for a class-A crate there
  should be none, and one that turns up means the class was wrong — change the
  route in `port/map.toml` and say why in its `note`.
- **A path into Rattle's own library.** In the dialect `core` and `alloc` both
  name `std`, and `#![no_std]` changes nothing; F's `use core::…` lines stay as
  they are and resolve.
- **A crate attribute.** `crate_edition = "2024"` is already in the BUILD
  file; `crate_features` lists what `cfg` is to find.
- **A size.** A large crate may need Rattle's `large` attribute, and its
  docstring says what it buys.

When it builds, `rx_library` has already produced `rx_zone.tests` and
`rx_zone.dev`. Run the crate's tests with `rx_test(name = "rx_zone_test", crate = ":rx_zone")`
in its BUILD file; every `#[test]` function is proved like any other function.

Move the `status` to `builds`.

## 5. Then the contracts

A contract is `requires` and `ensures` on a function, written in AnTT, with
its proof in the crate's `specs/` and `proofs/`. Start where F already knew
the answer:

- what F proved under Kani and Verus (the frame's watermark, the capability
  file, the admission arithmetic of F's RFC 0050);
- the invariants F's RFCs name in prose — `scene`'s "a commit is atomic or it
  is nothing" is the first thing in the tree worth one;
- the bounds at a trust boundary, which is what `abi` is.

One function at a time. A contract on one function does not wait for its
neighbours, and the build proves each on every run.

When the crate's verdict passes with its contracts, move the `status` to
`contracted`.

## 6. What a port must not do

- **Add `proved = False`, an `unproved` module, an axiom or foreign code** to
  make something build. The build refuses it outside `kernel/entry`
  (RFC 0003). The answer is a weaker claim or an open goal in
  `docs/TECHNICAL-DEBT.md`, with a task that owes it.
- **Name a source of nondeterminism** outside `kernel/env`
  (`rx lint determinism`); an exception goes in `tools/policy/determinism.toml`
  with its reason.
- **Put a privileged instruction in the crate.** It goes to `kernel/entry`
  (`docs/port/freestanding.md`).
- **Say it boots.** Until X3 nothing of this is linked for the machine
  (RFC 0007).
- **Change a file's licence line.** F's code is ours and is `Apache-2.0 OR
  MIT` here as it was there; the line stays first.

## 7. Close it

`bazel test //...`, `rx lint`, the task's exit in `TODO.md`, the row's status
in `port/map.toml`, and a report that says what was verified and what was not.
