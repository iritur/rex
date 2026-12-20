# Threat model

What is trusted, what is proved, and what is merely checked. A guarantee is
only as good as what it leaves out, so this file is first a list of what is
left out.

Rattle's own threat model trusts its build: Bazel, the rules and the caches.
rex inherits that trust and adds to it. Nothing here is a claim that the
trusted set is small enough; it is the list a reader needs to decide.

## The assets

1. **What a proof means.** That a crate passed its verdict says the code does
   what its contracts say, on every run, for every input the contract allows.
   If a non-proof can pass for a proof, every proof in the tree is worth less.
2. **What a number means.** That a claim's number was measured on the machine
   and the compiler it names, and that another run of the same commit
   reproduces it.
3. **The image.** The bytes that boot, once there are any.

## What is trusted

| trusted                                  | why it has to be                                   | what holds it |
|------------------------------------------|----------------------------------------------------|---------------|
| Bazel, and Rattle's rules under it       | the verdict exists only as a build                  | pinned by Rattle's commit (`tools/toolchain/pin.toml`); Bazel's version in `.bazelversion`, equal to Rattle's own |
| the Rattle compiler, once built          | it carries the proof to the bytes                  | its SHA-256 in `tools/toolchain/rattle.lock`, written by `rx doctor --record`, never by hand |
| the logic's axioms                       | a proof is relative to them                        | none are used: `tools/policy/trusted.bzl` lists none, and an axiom is refused everywhere unless listed |
| the model of the machine, `x86-model`    | proofs about instructions are relative to it, and the bare-metal theorem (RFC 0007, step 3) will state the entry layer in it | built and checked in Lean in Rattle's tree; shown to run real software whole — Linux 7.0 boots from reset on four processors, nginx serves TLS 1.3, a JVM runs with its JIT (`x86-model/x86-examples/`), every state of a run proved reachable |
| the trusted base, `kernel/entry`         | Rattle cannot express the privileged instructions today (RFC 0007) | one registry file; every rule reads it at load time; widening it is an RFC (RFC 0003) |
| the C toolchain that assembles the entry layer | the entry layer is assembly and C                | the machine's own `gcc`; a toolchain bump is its own commit |
| QEMU                                     | every boot test and every claim about a boot is a run on it | a program of the machine, never fetched by the build; the machine's arguments are fixed in `tools/bazel/tests.bzl` |
| the Go SDK and the tool's two modules    | `rx` reads the tree                                | fetched by Bazel and checked by `go.sum` and `MODULE.bazel.lock` |

## What is proved, not trusted

Every crate under `kernel/` and `user/` is proved by its build or it does not
build. That includes `unsafe`: in Rattle an `unsafe` block is a claim that
must be discharged by a hand proof, so `ring`'s sixty-eight uses are part of
what the verdict covers and not a hole in it. A crate that cannot be proved
says so with a weaker claim or an open goal; the build refuses the third
option, which is to skip the proof (RFC 0003, RFC 0006).

The host programs under `host/` are proved too, and are never in the image.

## The model is a premise, and what shows it a good one

Everything rex proves is proved *of the model*, so the model's faithfulness
is inherited as a premise, not established here. What shows the premise a
good one is in Rattle's tree, not in this one: `x86-model/x86-examples/`
runs unmodified real software on the model — a full Linux boot from reset,
a web server over TLS 1.3, a JIT compiler — with every state proved
reachable. And its authors say plainly what that does not show: the examples
are weak tests of the model's rules (run against copies with rules broken on
purpose, many still passed; none noticed a broken parity flag). The model's
authority is its Lean-checked construction; the examples say it is faithful
enough to run the world, and no further. A proof in rex is a proof about
that artifact, at that commit, and no stronger.

## What is checked, and by what

Checked is weaker than proved and stronger than hoped. Each of these is a rule
a tool enforces after the fact, on a machine somebody ran it on:

- **The layers.** A crate that depends above its layer is refused at load time
  (`tools/bazel/crates.bzl`), which is as strong as a build rule and stronger
  than a lint. A source file *in no layer at all* is only found by
  `rx lint frame`.
- **Determinism.** `rx lint determinism` finds the tokens of the list in code
  and not in comments. It cannot see a source of nondeterminism that is not on
  the list; the list is F's, and a row leaves on evidence (RFC 0008).
- **The registries.** `rx lint registries`, `exits`, `debt` and `snapshot`
  keep `TODO.md`, the claims and the RFCs from contradicting each other.
- **The licences.** `rx lint licensing` reads first lines.
- **The contracts.** `rx audit` reads each public contract of the three layers
  as REVIEW.md asks a person to, with what it rests on, and for the shapes
  Rattle's own threat model lists as misleading. The `rx lint contract-*`
  checks hold the tree to the warnings; `tools/policy/contracts.toml` is
  where one is kept, with its reason. What a contract *should* say is still
  a person's to read.

Each check has a test that breaks its rule once, because a check that has
never refused anything is indistinguishable from one that cannot
(`tools/rx/internal/policy/policy_test.go`).

## What is not trusted, and what keeps it out

| not trusted                         | how it is kept out                                                     |
|-------------------------------------|------------------------------------------------------------------------|
| a change to `tools/policy/trusted.bzl` | needs an RFC; a reviewer reads the RFC before the diff; `rx lint frame` still reads the sources |
| a change to `.bazelversion` or the pin | `rx doctor` reports a build that disagrees with Rattle's; the smoke crates fail to build |
| a proof that is weaker than it looks | `rx audit` lists the contracts to read, and the shapes Rattle's threat model says mislead; `rx lint contract-*` holds the tree to them; then review (`REVIEW.md`, §4): a contract is read as a claim about the code beside it |
| foreign code (`cc_deps`, `rust_deps`) | refused outside the base; a foreign function's contract is an axiom |
| imported code under another licence | reachable only over a ring, never linked into the permissive tree (LICENSING.md) |
| a pull request                       | the gate runs `bazel test //...`, which is what a session runs; a number in a request is not a number until it names its machine |
| a test that passes for seeing nothing | whole-tree checks fail when they cannot find a checkout (RFC 0010) |

## What this model does not cover

- **The hardware.** QEMU is not a processor. Everything here is about a run
  on the emulator until F's E5 (real hardware) is reached.
- **Side channels.** Nothing in this tree is a claim about timing, power or
  speculation. `ring`'s constant-time claims, where F made them, are claims
  about instructions issued and not about a processor's behaviour.
- **The build machine.** A machine that runs the build can lie about the
  build. The lock pins a compiler, not a machine; that is why a number is
  recorded only on one that can defend it (`records/claims/README.md`).
- **A second architecture.** There is one (RFC 0011).
