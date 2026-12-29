// This example sends every received line back to the host.
//
// Use it with the digiusb-term host program from this repository.
package main

import "github.com/jespino/digisparkusb/digiusb"

func main() {
	digiusb.Begin()
	for {
		digiusb.WriteString("Waiting for input...\n")
		echoLine()
	}
}

// echoLine echoes the input up to and including the next newline.
func echoLine() {
	for {
		c, ok := digiusb.ReadByte()
		if !ok {
			digiusb.Delay(10)
			continue
		}
		digiusb.WriteByte(c)
		if c == '\n' {
			return
		}
	}
}
