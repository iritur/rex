# Freestanding: what it takes to boot from Rattle code

Rattle compiles a program for one target today, `x86_64-linux`: a Linux
process, started by libc, with an operating system under it. That names the
runtime assumptions bundled into today's one target, not a limit of the
architecture: the machine code Rattle emits is x86-64 either way, and a
kernel of ours is reached from here in three steps (RFC 0007) — linked
unproved, then a bare target, then the bare theorem. This page says what
stands between, where each thing lives in Rattle, and which step it belongs
to. It is written from reading Rattle at commit `3237c1496`; the page
numbers are paths.

Until the first step is done, **the frame is a library** and the only image is
the entry layer (`kernel/entry/`). No sentence in this tree says the kernel
boots.

## Where the one target is decided

Four places, and a fifth in the build:

| what                                  | where                                              |
|---------------------------------------|----------------------------------------------------|
| the only string the compiler resolves | `compiler/resolve/src/collect/options.rt` (`"x86_64-linux" => Some(BuildTarget::X64Linux)`) |
| the target the logic states           | `logic/semantics/language/src/Target.antt`          |
| a bare platform table, already there  | `logic/statements/src/Linking/Bare.antt`           |
| the build's choice of logic           | `bazel/BUILD.bazel`, `logic_for(verdict)`, which forces `linux_logic` for every verdict |

That a bare platform table exists in the linking statements is the most
encouraging line in this file: the second step is a target that states it,
not a target invented from nothing.

## What Rattle does not have

Each is something F's kernel uses, with what F used it for and what replaces
it or why it waits.

| Rattle lacks            | F used it for                                     | in rex                                                |
|-------------------------|---------------------------------------------------|-------------------------------------------------------|
| a freestanding target   | the whole kernel                                  | steps 1–3 below; until then the frame is a library    |
| `asm!`, `global_asm!`   | 48 and 6 uses: boot stub, interrupt entry and exit, ring 3 entry, AP startup, page-table flushes, port I/O | the trusted entry layer, `kernel/entry/` (RFC 0003); `asm fn` exists in Rattle but forbids privileged instructions and `push`/`pop` |
| `static mut`            | a few places in the frame                         | nothing needed: Rattle's `static` with interior mutability behind a hand proof; `rx lint percpu` holds the frame to two files |
| `union`, `repr(packed)` | viewing device bytes as a structure                | F's rule already forbade the cast outside the frame; in rex it is nowhere, and `abi` decodes instead |
| `volatile`              | 96 uses: device registers, the exit device        | port I/O through the entry layer; memory-mapped registers through a proved accessor (owed, step 2) |
| `include_bytes!`        | the component files inside the image              | Bazel's `srcs` and a link step (owed, step 1) |

What Rattle has that F's checkers did not: `unsafe` is **verified**. A use of
`unsafe` in Rattle must carry a hand proof in separation logic, so `ring`'s
sixty-eight uses become part of the verdict rather than a hole in it.

## What the entry layer holds today, and what it will

`kernel/entry/` is the trusted base. Its seed boots in QEMU, writes a line to
the serial port and exits 33 through the device F's claims are denominated in.
That is all it does; it is there to prove the boot-test rule before anything
depends on it.

F's entry layer is `kernel/src/arch/x86_64/`: 13,210 lines in twenty files.
Mapped by what Rattle can state:

| file(s) in F                                   | what it does                                  | goes to                        |
|------------------------------------------------|-----------------------------------------------|--------------------------------|
| `boot.rs`, `multiboot.rs`                      | the Multiboot handoff, the boot memory map    | `kernel/entry` (step 1); the *reading* of the map is Rattle |
| `paging.rs`                                    | page tables, the higher half, the direct map  | the table *building* is Rattle (safe code over a frame allocator); `invlpg`, `mov cr3` are entry |
| `gdt.rs`, `idt.rs`, `tss`                      | descriptor tables, the task segment           | the *contents* are Rattle; `lgdt`, `lidt`, `ltr` are entry |
| `apic.rs`, `pit.rs`, `pic.rs`, `rtc.rs`        | timers and interrupt controllers              | register writes through entry; the policy is Rattle |
| `ap.rs`, `smp.rs`                              | starting the other cores                      | `global_asm!` startup is entry; the handshake (`smp.rs`'s four words) is Rattle |
| `ring3.rs`                                     | entering and leaving user mode                | entry (`swapgs`, `sysretq`, `iretq`) |
| `port.rs`, `serial.rs`                         | port I/O and the serial line                  | entry (`in`, `out`) |
| `acpi.rs`, `pci.rs`, `probe.rs`, `dma.rs`, `vtd.rs`, `virtio.rs` | discovery and device setup          | mostly Rattle: decoding structures is safe code; the few `in`/`out`/MSR accesses are entry |

Four files outside `arch/` use `asm!` too — `doorbell.rs`, `main.rs`,
`ring.rs`, `smp.rs` — and each is one privileged instruction behind a safe
function. Those functions become entry-layer calls.

The privileged instructions named in F, and therefore the least the entry
layer will hold: `cli`, `sti`, `hlt`, `lgdt`, `lidt`, `ltr`, `invlpg`,
`mov cr0/cr3/cr4`, `rdmsr`, `wrmsr`, `swapgs`, `cpuid`, `in`, `out`, `rdtsc`.

## The three steps

### Step 1 — X3: linked, unproved

The frame's Rattle code is compiled for `x86_64-linux` and linked into the
image beside the entry layer, with libc's parts left out.

What it needs of the build: a link that takes Rattle's objects without the
Linux runtime (`rattle_exports` and `rattle_join` in Rattle's rules are the
nearest thing: they add a crate's code to an image that links its exports, and
their docstrings say no verdict covers the result). What it needs of rex: the
frame built as a library whose entry points the entry layer can call, and a
boot test that passes 33 with Rattle code on the stack.

What it does not have: any claim that the link preserved a proof. The image is
named for it and every claim measured on it says so.

### Step 2 — the bare target

Rattle gains a target with no operating system: `Target.antt` states it,
`Bare.antt`'s platform table is its machine, and `logic_for` stops forcing
the Linux logic. The compiler emits for it. The code's proofs hold; the link
is a separate statement.

This is work in Rattle, and its exit is a test in Rattle's tree: a program
with a `main` and no `std` builds for the bare target and its verdict passes.
In rex it is owed as a task, and rex can prepare for it by keeping the frame
free of everything the Linux target provides.

### Step 3 — X4: the bare theorem

The link is stated and proved: what the entry layer does to the machine is in
the logic, and the trusted base shrinks to what the logic still cannot say.

The statement is made in `x86-model`, the model that runs unmodified Linux
from reset on four processors with every state proved reachable
(`x86-model/x86-examples/` in Rattle's tree) — which is what makes it a claim
about the machine and not only about a formalism.

Its exit is a verdict on an image. Until then the entry layer is trusted, and
`docs/THREAT-MODEL.md` says so.

## What can be done today

- Port the frame's logic as the dialect, on the build machine, with its unit
  tests (RFC 0005). Everything in the table above marked *Rattle* is that work,
  and it is most of the frame by lines.
- Keep every privileged instruction behind a function in one place, so step 1
  has a short list to link and step 3 has a short list to state.
- Read `Bare.antt`. If the platform table already describes QEMU's `q35`
  machine closely enough, step 2 is smaller than it looks, and that is worth
  knowing before X3 begins.
