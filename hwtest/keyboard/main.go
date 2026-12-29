// This is the firmware for the keyboard hardware test. It types all printable
// ASCII characters and returns to the bootloader.
package main

import (
	"github.com/jespino/digisparkusb/hwtest/bootloader"
	"github.com/jespino/digisparkusb/keyboard"
)

func main() {
	keyboard.Begin()
	keyboard.Delay(5000)
	for c := byte(' '); c <= '~'; c++ {
		keyboard.WriteByte(c)
	}
	keyboard.WriteByte('\n')
	keyboard.Delay(1000)
	bootloader.Enter()
}
