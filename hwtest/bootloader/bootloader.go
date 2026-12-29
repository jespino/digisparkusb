//go:build attiny85

// Package bootloader restarts the Digispark in its bootloader, so the hardware
// tests can upload the next program without unplugging the board.
package bootloader

import "device/avr"

// Enter starts the bootloader by jumping to the reset vector, which Micronucleus
// has replaced with a jump to itself.
//
// A watchdog reset would be more thorough, but Micronucleus 1.x doesn't disable
// the watchdog and would be reset over and over again.
func Enter() {
	avr.Asm("cli")
	// The bootloader expects the registers to have their reset values.
	avr.GIMSK.Set(0)
	avr.PCMSK.Set(0)
	avr.GIFR.Set(0xff)
	avr.TIMSK.Set(0)
	avr.TCCR0A.Set(0)
	avr.TCCR0B.Set(0)
	avr.PORTB.Set(0)
	avr.DDRB.Set(0)
	avr.Asm("clr r30\nclr r31\nijmp")
}
