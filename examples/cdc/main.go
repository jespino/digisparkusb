// This example sends back everything it receives on the serial port. Sending 0
// or 1 also turns the LED off or on.
package main

import (
	"machine"

	"github.com/jespino/digisparkusb/cdc"
)

func main() {
	led := machine.LED
	led.Configure(machine.PinConfig{Mode: machine.PinOutput})
	cdc.Begin()
	for {
		cdc.Refresh()
		c, ok := cdc.ReadByte()
		if !ok {
			continue
		}
		cdc.WriteByte(c)
		switch c {
		case '0':
			led.Low()
		case '1':
			led.High()
		}
	}
}
