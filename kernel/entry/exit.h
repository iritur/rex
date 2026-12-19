// SPDX-License-Identifier: Apache-2.0 OR MIT

#ifndef RX_ENTRY_EXIT_H
#define RX_ENTRY_EXIT_H

/*
 * The three bytes the exit device takes, and where the numbers come from.
 * QEMU's isa-debug-exit device sits on port 0xf4; a byte written there ends
 * the machine, and QEMU then exits with the status `(byte << 1) | 1`. So
 * 0x10 gives 33, 0x11 gives 35 and 0x12 gives 37, which are the three
 * statuses tools/bazel/tests.bzl accepts and the three things a boot can say:
 * that it reached its end, that it refused, and that it panicked.
 */
#define RX_EXIT_OK 0x10
#define RX_EXIT_REFUSED 0x11
#define RX_EXIT_PANIC 0x12

/*
 * Writes the byte to port 0xf4 and ends the machine. On real hardware the
 * write lands on an unused port and the core is parked instead, so the
 * function never returns; saying so here is what lets rx_entry_main end
 * without a path past its own exit.
 */
void rx_exit(unsigned byte) __attribute__((noreturn));

#endif
