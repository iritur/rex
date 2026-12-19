// SPDX-License-Identifier: Apache-2.0 OR MIT

// The seed's way in. QEMU's -kernel loader implements Multiboot 1: it scans
// the first 8192 bytes of the image for a header whose magic, flags and
// checksum sum to zero, then loads the ELF and jumps to its entry in 32-bit
// protected mode with paging off, interrupts off and flat data and code
// segments covering the whole address space. EAX holds 0x2badb002 and EBX the
// boot information; the seed reads neither, because a boot it cannot report
// is not worth the registers it would take to describe.

	.section .multiboot, "a", @progbits
	.align 4
	.long 0x1badb002			// the magic a Multiboot 1 loader looks for
	.long 0x00000003			// flags: page-aligned modules, memory map wanted
	.long -(0x1badb002 + 0x00000003)	// checksum: the three words sum to zero

	.text
	.globl _start
	.type _start, @function
_start:
	// A stack of its own, reserved by linker.ld and grown down from its
	// top. The loader gives segments but no stack, and the first thing C
	// code does with an uninitialised esp is lose its return address.
	movl $_stack_top, %esp

	// The loader places the loadable sections of an ELF image but zeroes
	// nothing, so the seed's own .bss is cleared here, before any C runs.
	// F's linker script records the same discovery: multiboot does not
	// promise it.
	movl $_bss_start, %edi
	movl $_bss_end, %ecx
	subl %edi, %ecx
	xorb %al, %al
	cld
	rep stosb

	call rx_entry_main

	// rx_entry_main ends the machine and does not come back. If it ever
	// did, park here, where the state is still what the loader handed over.
1:	cli
	hlt
	jmp 1b
	.size _start, . - _start
