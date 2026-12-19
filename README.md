# rex

rex is an operating system written in **Rattle**, a dependently-typed language
whose contracts are proved in AnTT and carried to the bytes by a verified
backend. It is the F operating system rewritten whole: every crate, every
property, every claim — and, where Rattle can, proved rather than checked.

`rx` is its short form, and the name of the tool that reads the tree.

## What is true today

Read this before anything else on the page.

**A Rattle compiler exists on the development machine — recorded by the sum
of its bytes in `tools/toolchain/rattle.lock` — and the toolchain's proof is
in: Rattle's own three test crates are built and proved by this tree's build.**
The twenty-seven crates are slots: a BUILD file with F's own dependency edges
and a placeholder `src/lib.rs`. No line of rex's operating system has been
compiled yet. What exists, and what is verified by `bazel test //...`, is
everything around the code:

- the **build**: a Bazel module that resolves Rattle's own by path and pins it
  by commit (`MODULE.bazel`, `tools/toolchain/pin.toml`);
- the **rules** that hold a crate to the project's policy while its BUILD file
  loads, each refusal shown refusing (`tools/bazel/`, `bazel test //tools/bazel:all`);
- **`rx`**, the tool that reads the tree: seventeen policy checks, the
  registries, the map from F, and the machine check (`tools/rx/`);
- the **entry layer's seed**, which boots in QEMU and exits 33 through the
  device F's claims are denominated in (`kernel/entry/`);
- the **process**: `TODO.md` as a dependency graph, the claims inherited from
  F and marked unmeasured, the intents, the RFCs.

## Start here

```
bazel test //...
```

It needs Bazelisk (as `bazel`; the version is in `.bazelversion`), QEMU and a C
compiler. It fetches its own Go. It is what a session runs before asking for
review, and what the gate runs before merging.

`AGENTS.md` is the short way into the tree: what is where, the rules and why
each is a rule, the commands, and the mistakes that have already been made
here once.

## The layout

Seven directories, and each is one thing (RFC 0001):

```
rex/
├── kernel/    the frame and the libraries it links
│              abi  env  ring  hash  blob  zone  index  generation
│              interface  scene  semantic  text  input  frame  entry
├── user/      the components: init  panel  store  assembler  supervisor
│              objects  compositor  virtio_blk  virtio_net  virtio_gpu
│              virtio_input
├── host/      bench  sim: programs that run on the build machine
├── tools/     bazel/  rx/  smoke/  toolchain/  policy/
├── port/      map.toml: the map from each crate of F to its twin
├── docs/      rfc/  port/  sdlc.md  THREAT-MODEL.md  …
└── records/   claims/  intent/  evals/
```

A crate's directory says what it may depend on. A kernel library names kernel
libraries only; a component names kernel libraries and components; only the
frame and a host program name the frame; nothing that boots names `host/`. The
build enforces it where the BUILD file loads.

## The route from F

F's code comes across in two passes (RFC 0005). First as Rust in Rattle's
dialect, which Rattle proves memory-safe and asks no contract of; a crate
builds, its tests pass. Then the contracts, in AnTT beside the code, starting
with what F proved under Kani and Verus and what its RFCs name in prose.

Three kinds of crate take three routes (`rx port map` prints the whole table):

- **Safe `no_std` Rust** (twenty-four crates): the dialect, then contracts.
- **`unsafe` that needs no privilege** (`ring`, sixty-eight uses): the `unsafe`
  stays, and in Rattle it is verified: each use carries a hand proof.
- **Privileged** (`abi`'s one `syscall`, the frame's `arch/x86_64`): the
  trusted entry layer, outside every verdict, until the bare-metal route
  exists (RFC 0007).

Rattle today compiles for one target, a Linux process. A kernel is not one, so
the kernel does not boot from Rattle code until the first bare-metal step, and
`docs/port/freestanding.md` says exactly what that step needs in Rattle itself.

## What comes next

`TODO.md` is the work, as a dependency graph. `rx todo` says what is available
now. The toolchain is in place and proved — the next milestone is the first
twin of F building in Rattle's dialect:

```
bazel run //tools/rx/cmd/rx -- port scan env     # what the port must carry
bazel run //tools/rx/cmd/rx -- port import env -write
bazel build //kernel/env:rx_env                  # the first rex crate to compile
```

## Reading order

1. `AGENTS.md` — the tree, the rules, the commands.
2. `docs/rfc/README.md` — the eleven decisions and what each would cost.
3. `docs/port/porting.md` — how a crate comes across.
4. `docs/THREAT-MODEL.md` — what is trusted, and why everything else is proved.
5. `docs/sdlc.md` — how work is proposed, decided, built, proved and released.

## Licence

Apache-2.0 OR MIT (`LICENSING.md`). What is imported keeps the licence it came
with; `NOTICE.md` says where each file came from.
