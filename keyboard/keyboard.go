//go:build attiny85 || !baremetal

// Package keyboard makes the Digispark act as a USB keyboard. It is a port of
// the DigiKeyboard library for Arduino.
package keyboard

import (
	"github.com/jespino/digisparkusb/vusb"
)

import "C"

// The report sent to the host: modifiers and one key.
var report [2]byte

var idleRate byte

//export keyboardLookup
func keyboardLookup(c byte) uint8

// Begin connects the keyboard to the host.
func Begin() {
	vusb.Configure()

	// The host may ignore the first report, so make it one without keys.
	vusb.SendInterrupt(&report[0], uint8(len(report)))
}

// Update handles pending USB requests. It must be called at least every 50ms,
// unless the program is waiting in one of the other functions.
func Update() {
	vusb.Poll()
}

// Delay waits for the given number of milliseconds while handling USB
// requests.
func Delay(ms uint16) {
	vusb.Delay(ms)
}

// SendKeyPress presses a key together with the given modifiers, without
// releasing it. Send key 0 without modifiers to release all keys.
//
// It blocks until the host has received the previous key press.
func SendKeyPress(key Key, modifiers Modifiers) {
	for !vusb.InterruptReady() {
		vusb.Poll()
	}
	report[0] = byte(modifiers)
	report[1] = byte(key)
	vusb.SendInterrupt(&report[0], uint8(len(report)))
}

// SendKeyStroke presses and releases a key together with the given modifiers.
func SendKeyStroke(key Key, modifiers Modifiers) {
	SendKeyPress(key, modifiers)
	SendKeyPress(0, 0)
}

// WriteByte types an ASCII character, assuming that the host uses a US keyboard
// layout. Characters that are not on the keyboard are ignored.
func WriteByte(c byte) {
	code := keyboardLookup(c)
	if code == 0 {
		return
	}
	var modifiers Modifiers
	if code&0x80 != 0 {
		modifiers = ModShiftRight
	}
	SendKeyStroke(Key(code&0x7f), modifiers)
}

// Write types ASCII text. See WriteByte.
func Write(data []byte) {
	for _, c := range data {
		WriteByte(c)
	}
}

// WriteString types ASCII text. See WriteByte.
func WriteString(s string) {
	for i := 0; i < len(s); i++ {
		WriteByte(s[i])
	}
}

//export usbFunctionSetup
func usbFunctionSetup(rq *vusb.Request) uint8 {
	if rq.Type&vusb.TypeMask != vusb.TypeClass {
		return 0
	}
	switch rq.Request {
	case vusb.HIDGetReport:
		vusb.Reply(&report[0])
		return uint8(len(report))
	case vusb.HIDGetIdle:
		vusb.Reply(&idleRate)
		return 1
	case vusb.HIDSetIdle:
		idleRate = rq.ValueHi
	}
	return 0
}
