//go:build attiny85 || !baremetal

// Package joystick makes the Digispark act as a USB game controller with six
// axes and 16 buttons. It is a port of the DigiJoystick library for Arduino.
//
// Changes are sent to the host by Update and Delay. When the same property is
// changed again before it was sent, the old value is lost, so call Delay
// between changes.
package joystick

import (
	"github.com/jespino/digisparkusb/vusb"
)

import "C"

// Center is the value of an axis in its center position.
const Center = 128

const reportSize = 8 // six axes, 16 buttons

var (
	pending  = [reportSize]byte{Center, Center, Center, Center, Center, Center}
	sent     [reportSize]byte // the last report passed to the driver
	idleRate byte
)

// Begin connects the joystick to the host. All axes start in the center.
func Begin() {
	vusb.Configure()
}

// Update handles pending USB requests and sends the state of the joystick to the
// host. It must be called at least every 50ms, unless the program is waiting in
// Delay.
func Update() {
	vusb.Poll()
	// Send the state even if it didn't change. The host doesn't know the state
	// otherwise: Linux ignores the first reports after opening the device.
	if vusb.InterruptReady() {
		sent = pending
		vusb.SendInterrupt(&sent[0], reportSize)
	}
}

// Delay waits for the given number of milliseconds while calling Update.
func Delay(ms uint16) {
	vusb.DelayFunc(ms, Update)
}

func set(index uint8, value byte) {
	pending[index%reportSize] = value
}

// SetX sets the position of the X axis: 0 is left, 255 is right.
func SetX(value uint8) {
	set(0, value)
}

// SetY sets the position of the Y axis: 0 is up, 255 is down.
func SetY(value uint8) {
	set(1, value)
}

// SetXRotation sets the rotation around the X axis.
func SetXRotation(value uint8) {
	set(2, value)
}

// SetYRotation sets the rotation around the Y axis.
func SetYRotation(value uint8) {
	set(3, value)
}

// SetZRotation sets the rotation around the Z axis.
func SetZRotation(value uint8) {
	set(4, value)
}

// SetSlider sets the position of the slider.
func SetSlider(value uint8) {
	set(5, value)
}

// SetButtons presses the buttons whose bit is set and releases all others. Bit
// 0 is the first button.
func SetButtons(buttons uint16) {
	set(6, byte(buttons))
	set(7, byte(buttons>>8))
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
