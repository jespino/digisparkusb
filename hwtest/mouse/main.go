// This is the firmware for the mouse hardware test. It performs a fixed list of
// actions and returns to the bootloader.
package main

import (
	"github.com/jespino/digisparkusb/hwtest/bootloader"
	"github.com/jespino/digisparkusb/mouse"
)

func main() {
	mouse.Begin()
	mouse.Delay(5000)
	mouse.MoveX(10)
	mouse.Delay(50)
	mouse.MoveY(-20)
	mouse.Delay(50)
	mouse.Move(-128, 127, 0)
	mouse.Delay(50)
	mouse.Scroll(-3)
	mouse.Delay(50)
	mouse.Click(mouse.ButtonLeft)
	mouse.Click(mouse.ButtonRight)
	mouse.Click(mouse.ButtonMiddle)
	mouse.Delay(1000)
	bootloader.Enter()
}
