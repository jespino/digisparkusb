// This is the firmware for the joystick hardware test. It performs a fixed list
// of actions and returns to the bootloader.
package main

import (
	"github.com/jespino/digisparkusb/hwtest/bootloader"
	"github.com/jespino/digisparkusb/joystick"
)

func main() {
	joystick.Begin()
	joystick.Delay(5000)
	joystick.SetX(0)
	joystick.Delay(50)
	joystick.SetY(255)
	joystick.Delay(50)
	joystick.SetXRotation(1)
	joystick.Delay(50)
	joystick.SetYRotation(2)
	joystick.Delay(50)
	joystick.SetZRotation(3)
	joystick.Delay(50)
	joystick.SetSlider(4)
	joystick.Delay(50)
	for i := 0; i < 16; i++ {
		joystick.SetButtons(1 << i)
		joystick.Delay(50)
	}
	joystick.SetButtons(0)
	joystick.Delay(1000)
	bootloader.Enter()
}
