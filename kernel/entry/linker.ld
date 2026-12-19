/* SPDX-License-Identifier: Apache-2.0 OR MIT */

/* The seed image, in the shape Multiboot 1 asks for: a 32-bit ELF, loaded at
 * 1 MiB, entry _start, and the header inside the first 8192 bytes of the
 * file — which is why .multiboot is linked first, at the front of the first
 * loadable segment. The loader places the loadable sections and zeroes
 * nothing, so .bss is reserved here and cleared by boot.S before any C runs.
 * The stack is reserved beside it; memory nobody has written to reads zero,
 * and a stack needs no clearing to be a stack. */

OUTPUT_FORMAT(elf32-i386)
ENTRY(_start)

SECTIONS {
	/* Below 1 MiB is firmware, the legacy device hole and the real-mode
	 * interrupt table. F's kernel loads here too. */
	. = 0x100000;

	.multiboot : { KEEP(*(.multiboot)) }

	.text : { *(.text .text.*) }
	.rodata : { *(.rodata .rodata.*) }
	.data : { *(.data .data.*) }

	.bss (NOLOAD) : {
		_bss_start = .;
		*(.bss .bss.*)
		*(COMMON)
		. = ALIGN(4);
		_bss_end = .;
	}

	/* Sixty-four kibibytes, the size F's boot processor's stack started
	 * with. boot.S grows it down from _stack_top. */
	.stack (NOLOAD) : {
		. = ALIGN(16);
		_stack_bottom = .;
		. += 64K;
		_stack_top = .;
	}

	/* Nothing the seed runs with: unwind tables describe frames a seed
	 * never throws across, and the comment and note sections name a build,
	 * not a boot. */
	/DISCARD/ : {
		*(.eh_frame)
		*(.eh_frame_hdr)
		*(.comment)
		*(.note .note.*)
		*(.gnu*)
	}
}
