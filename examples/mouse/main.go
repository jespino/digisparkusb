// This example moves the mouse pointer around in a square.
package main

import "github.com/jespino/digisparkusb/mouse"

func main() {
	mouse.Begin()
	for {
		mouse.MoveX(50)
		mouse.Delay(500)
		mouse.MoveY(50)
		mouse.Delay(500)
		mouse.MoveX(-50)
		mouse.Delay(500)
		mouse.MoveY(-50)
		mouse.Delay(500)
	}
}
