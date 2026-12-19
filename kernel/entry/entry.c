// SPDX-License-Identifier: Apache-2.0 OR MIT

// The seed's whole program: one line on the serial port, then the exit byte
// that says the boot reached its end. The line is what a trace compares; the
// byte is what the test asserts.

#include "exit.h"

// COM1 and its Line Status Register. Bit 5 of the LSR says the transmitter
// can take another byte, and polling it is the whole handshake: nothing else
// is running on the machine, so there is nothing to be interrupted for.
#define COM1 0x3f8
#define COM1_LSR (COM1 + 5)
#define LSR_TRANSMIT_EMPTY 0x20

static void outb(unsigned short port, unsigned char byte) {
	__asm__ volatile("outb %0, %1" : : "a"(byte), "Nd"(port));
}

static unsigned char inb(unsigned short port) {
	unsigned char byte;
	__asm__ volatile("inb %1, %0" : "=a"(byte) : "Nd"(port));
	return byte;
}

void rx_entry_main(void) {
	static const char line[] = "rex entry: ok\n";

	// No UART setup: QEMU hands the bytes to the serial log whatever the
	// divisor is programmed to, and the device answers the LSR with the
	// transmitter empty from reset. The seed programs nothing it does not
	// need.
	for (const char *p = line; *p != '\0'; ++p) {
		while ((inb(COM1_LSR) & LSR_TRANSMIT_EMPTY) == 0) {
		}
		outb(COM1, (unsigned char)*p);
	}

	rx_exit(RX_EXIT_OK);
}
