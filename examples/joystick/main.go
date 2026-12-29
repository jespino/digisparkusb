// This example moves the X axis of a joystick from left to right, and presses
// the first button while it is on the right side.
package main

import "github.com/jespino/digisparkusb/joystick"

func main() {
	joystick.Begin()
	for x := uint8(0); ; x++ {
		joystick.SetX(x)
		if x > joystick.Center {
			joystick.SetButtons(1)
		} else {
			joystick.SetButtons(0)
		}
		joystick.Delay(20)
	}
}
