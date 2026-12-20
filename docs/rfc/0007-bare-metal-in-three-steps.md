# RFC 0007: Bare metal in three steps, and the kernel does not boot before the first

- Status: accepted
- Date: 2026-12-19
- Affects: `kernel/frame/`, `kernel/entry/`, `docs/port/freestanding.md`,
  `TODO.md` (epochs X3 and X4), every claim of the form "it boots"

## Decision

Rattle today compiles a program for one target, `x86_64-linux`: a Linux
process, started by libc, with an operating system under it. A kernel is none
of those things. rex reaches the machine in three steps, each one a state the
tree can be in, and none of them is skipped:

1. **X3, linked unproved.** The frame's code is compiled by Rattle for what it
   has, and linked into the image beside the trusted entry layer. The
   instructions are Rattle's; the claim that the link preserved the proofs is
   not made, and the image says so. It boots, and a boot test measures it.
2. **The bare target.** Rattle gains a target with no operating system under
   it: the platform table and the model of the machine are stated in the logic
   and the compiler emits for it. The code's proofs hold; the link is proved
   separately or not at all.
3. **X4, the bare theorem.** The link is stated and proved: what the entry
   layer does to the machine is in the logic, and the trusted base shrinks to
   what the logic still cannot say.

Until step 1, the frame is a library. Its pure logic is built and tested on
the build machine; the only image is the entry layer; and **no sentence in
this tree says the kernel boots.**

## Context

The anchor points are known, because they were read before this record was
written: the compiler resolves exactly one string, `"x86_64-linux"`, to a build
target (`compiler/resolve/src/collect/options.rt`); the logic's `Target.antt`
states one target; `logic/statements/src/Linking/Bare.antt` holds a table for
a bare platform; and the build's `logic_for(verdict)` forces the Linux logic
for every verdict. The language has no freestanding target, no `asm!`, no
`static mut`, no `union`, no volatile, no `include_bytes!`.

An `asm fn` exists and has limits that suit a kernel badly today: no
privileged instruction, no `push` or `pop`, a fixed calling convention. Every
one of those limits is a line in `docs/port/freestanding.md`, with what it
costs and which step it belongs to.

Pretending otherwise is the failure this record exists to prevent. A tree that
says "boots" about a library that has never been linked for the machine has
lost the meaning of the word F's claims are denominated in.

## Consequences

The port has an ordering it cannot argue with: the dialect (RFC 0005) and the
contracts come before the machine, because until step 1 there is no machine
to boot.

Step 1 is where the trusted base is largest, and it is the step the threat
model is least comfortable with: Rattle's code running on the machine on the
strength of a link nobody proved. It is marked unproved in `port/map.toml`,
in the image's name, and in every claim measured on it.

Steps 2 and 3 are work *in Rattle*, not in rex: a target table in the logic, a
platform model, a theorem about a linker script. They are owed as tasks with
exits in `TODO.md`, and their exits are observations in Rattle's own tree
(that its tests pass with the new target), not in this one.

## What would reverse this

The day Rattle upstream ships a freestanding target, step 2 has been done by
somebody else and steps 1 and 3 collapse into whatever remains: the link, and
the entry layer's statement.

The day a second bootloader or firmware path is needed (F's E5, real hardware),
the bare target has to state two machines, and `docs/port/freestanding.md`
gains a section per machine.

**Read 2026-12-20:** unchanged, and the anchors it lists are the ones the
first week confirmed — one target string in the compiler, the bare table
already in the logic's linking statements, and no sentence in this tree
saying the kernel boots.
