// This example types a line of text every five seconds. It assumes that the
// computer uses a US keyboard layout.
package main

import "github.com/jespino/digisparkusb/keyboard"

func main() {
	keyboard.Begin()
	for {
		keyboard.Delay(5000)
		keyboard.WriteString("Hello Digispark!\n")
	}
}
