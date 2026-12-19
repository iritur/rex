# The entry seed

One image, one line on the serial port, one byte to the exit device. This
directory is the smallest thing that proves `rx_boot_test` measures a boot:
the test passes exactly when QEMU exits with the status the exit byte asks
for, and the serial log under `bazel-testlogs/kernel/entry/boot/test.outputs/`
holds the line the image wrote.

It is not the entry layer. It is a seed, kept so small that everything in it
is either the contract with the emulator or the one instruction each side of
that contract needs. When the real entry layer is ported, everything in this
directory that is not the contract is replaced, and nothing of what is here
now survives in its present form.

```
bazel test //kernel/entry:all
```

## The exit-status contract

The machine carries QEMU's `isa-debug-exit` device on port 0xf4, and a byte
written there ends it, with QEMU exiting `(byte << 1) | 1`: `0x10` gives 33,
that the boot reached its end; `0x11` gives 35, that it refused; `0x12` gives
37, that it panicked. The three bytes are named once, in `exit.h`; `rx_exit`
in `exit.S` writes one; the rule that turns a status into a verdict is
`rx_boot_test` in `tools/bazel/tests.bzl`. The machine and the numbers are F's,
kept unchanged so that every number F published about a boot keeps its
meaning.

## What is built, and how

The image is 32-bit code, linked ELF32 directly — the linker script says
`OUTPUT_FORMAT(elf32-i386)`, so there is no conversion step after the link. It
is built through Bazel's auto-configured host toolchain, which compiles and
links for 32 bits (`gcc -m32`, `ld -m elf_i386`) without any 32-bit runtime
library; nothing in the image wants one, because it is freestanding. The
boot stub is AT&T-syntax assembly in `boot.S`; the Multiboot 1 header sits in
its own section at the front of the image, within the first 8192 bytes as the
protocol requires. `entry.c` writes `rex entry: ok` to COM1 by polling the
Line Status Register and calls `rx_exit`.

## What belongs here eventually

This is the trusted base's directory (`tools/policy/trusted.bzl` lists it): the
one place a verdict does not cover, because hand-written machine code has no
proof to give. F's `kernel/src/arch/x86_64` is where its port will come from,
and these are the parts of it that belong here eventually:

- the boot stub (`boot.rs`): Multiboot header, and the walk from 32-bit
  protected mode to 64-bit long mode;
- port and register access (`port.rs`), and the serial line (`serial.rs`);
- the descriptor tables (`gdt.rs`) and interrupt entry and exit (`idt.rs`);
- the context switch (`paging.rs`, `switch`) and the ring transitions
  (`ring3.rs`);
- starting a second core (`ap.rs`).

None of that is here yet. What is here is the 32-bit beginning of the first
bullet, the two `out`/`in` instructions the seed needs from the second, and
the exit device — enough to be measured, and nothing more.
