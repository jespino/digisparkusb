//go:build attiny85 || !baremetal

// Package mouse makes the Digispark act as a USB mouse with three buttons and a
// scroll wheel. It is a port of the DigiMouse library for Arduino.
//
// Movements and button changes are sent to the host by Update and Delay. When
// the same property is set again before it was sent, the old value is lost, so
// call Delay between changes.
package mouse

import (
	"github.com/jespino/digisparkusb/vusb"
)

import "C"

// Buttons is a bit set of mouse buttons.
type Buttons uint8

const (
	ButtonLeft Buttons = 1 << iota
	ButtonRight
	ButtonMiddle
)

const reportSize = 4 // buttons, x, y, wheel

var (
	pending  [reportSize]byte // the next report
	sent     [reportSize]byte // the last report passed to the driver
	changed  bool             // whether pending must be sent
	idleRate byte
)

// Begin connects the mouse to the host.
func Begin() {
	vusb.Configure()
}

// Update handles pending USB requests and sends changes to the host. It must be
// called at least every 50ms, unless the program is waiting in Delay.
func Update() {
	vusb.Poll()
	if !changed || !vusb.InterruptReady() {
		return
	}
	changed = false
	sent = pending
	vusb.SendInterrupt(&sent[0], reportSize)

	// Movements are relative, so must be sent only once.
	pending[1] = 0
	pending[2] = 0
	pending[3] = 0
}

// Delay waits for the given number of milliseconds while calling Update.
func Delay(ms uint16) {
	vusb.DelayFunc(ms, Update)
}

func set(index uint8, value byte) {
	pending[index%reportSize] = value
	changed = true
}

func setDelta(index uint8, delta int8) {
	if delta == -128 {
		delta = -127 // -128 is not allowed by the report descriptor
	}
	set(index, byte(delta))
}

// MoveX moves the pointer to the right, or to the left if delta is negative.
func MoveX(delta int8) {
	setDelta(1, delta)
}

// MoveY moves the pointer down, or up if delta is negative.
func MoveY(delta int8) {
	setDelta(2, delta)
}

// Scroll turns the scroll wheel up, or down if delta is negative.
func Scroll(delta int8) {
	setDelta(3, delta)
}

// Move moves the pointer and turns the scroll wheel at the same time.
func Move(x, y, wheel int8) {
	MoveX(x)
	MoveY(y)
	Scroll(wheel)
}

// SetButtons presses the given buttons and releases all others.
func SetButtons(buttons Buttons) {
	set(0, byte(buttons))
}

// Click presses and releases the given buttons.
func Click(buttons Buttons) {
	SetButtons(buttons)
	flush()
	SetButtons(0)
	flush()
}

// flush waits until all changes have been received by the host.
func flush() {
	for changed || !vusb.InterruptReady() {
		Update()
	}
}

//export usbFunctionSetup
func usbFunctionSetup(rq *vusb.Request) uint8 {
	if rq.Type&vusb.TypeMask != vusb.TypeClass {
		return 0
	}
	switch rq.Request {
	case vusb.HIDGetReport:
		vusb.Reply(&sent[0])
		return reportSize
	case vusb.HIDGetIdle:
		vusb.Reply(&idleRate)
		return 1
	case vusb.HIDSetIdle:
		idleRate = rq.ValueHi
	}
	return 0
}
