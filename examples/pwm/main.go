// This example sets the brightness of the LED using PWM. The host sends a byte
// between 0 (off) and 255 (on).
//
// The LED is on P1, which is connected to Timer0. That can be combined with USB
// as long as it uses the period that the USB driver has selected.
package main

import (
	"machine"

	"github.com/jespino/digisparkusb/digiusb"
	"github.com/jespino/digisparkusb/vusb"
)

func main() {
	digiusb.Begin()

	// This must be done after Begin.
	pwm := machine.Timer0
	pwm.Configure(machine.PWMConfig{Period: vusb.Timer0Period})
	channel, _ := pwm.Channel(machine.LED)

	for {
		digiusb.Refresh()
		if c, ok := digiusb.ReadByte(); ok {
			pwm.Set(channel, uint32(c))
		}
	}
}
