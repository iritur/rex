// SPDX-License-Identifier: Apache-2.0 OR MIT

// The exit: one dword to the device on port 0xf4. What the byte means is in
// exit.h; this file holds only the instruction that carries it, and it is
// assembly because `out` is not something a compiler calls a function for.

	.text
	.globl rx_exit
	.type rx_exit, @function
rx_exit:
	movl 4(%esp), %eax		// the byte, by the C calling convention
	movl $0xf4, %edx		// the device
	outl %eax, %dx

	// Under QEMU the out above ends the machine, so only hardware gets
	// here, where the write landed on a port with nothing behind it. Park
	// with interrupts disabled; a seed with nowhere left to go has no
	// business returning into whatever called it.
1:	cli
	hlt
	jmp 1b
	.size rx_exit, . - rx_exit
