//go:build attiny85 || !baremetal

// Package vusb is a software-only low-speed USB device driver for the
// Digispark (ATtiny85), based on V-USB by Objective Development.
//
// Most programs should not use this package directly but one of the device
// packages built on top of it: digiusb, cdc, keyboard, mouse or joystick.
//
// # Implementing a device
//
// Exactly one device can be linked into a program. A package implements a
// device by defining the following symbols:
//
//   - vusbDeviceDescriptor, vusbConfigDescriptor, vusbReportDescriptor and
//     vusbProductString: the USB descriptors. These must be stored in flash
//     (section .progmem.data) and hence must be written in C.
//   - usbFunctionSetup: a Go function exported with that name which handles
//     class and vendor requests. See [Request].
//   - usbFunctionWriteOut: optional, a Go function exported with that name with
//     the signature func(data *[8]byte, length uint8). It is called from [Poll]
//     with the data that is received on an OUT endpoint.
//
// HID devices have one interface with one interrupt endpoint, number 1. Other
// devices don't define vusbReportDescriptor. They can use IN endpoints 1 and 3
// and any OUT endpoint.
//
// # Timing
//
// The driver bit-bangs the USB signals from an interrupt handler, which can
// only tolerate interrupts being disabled for about 3µs. Keep that in mind when
// writing interrupt handlers or using interrupt.Disable.
//
// The timer interrupt of the TinyGo runtime takes longer than that and fires
// every 16µs, so [Configure] replaces it with one that can be interrupted and
// fires every 4ms. time.Sleep keeps working, with a resolution of about 4ms.
// PWM on Timer0 must be configured with a period of [Timer0Period], after the
// call to Configure.
//
// The host expects an answer to its requests within 50ms, so [Poll] has to be
// called regularly. Use [Delay] instead of time.Sleep to wait for more than a
// few milliseconds.
package vusb

import (
	"device/avr"
	"runtime/volatile"
	"unsafe"
)

/*
#cgo CFLAGS: -Wno-tautological-constant-compare
*/
import "C"

const (
	cpuFrequency = 16500000 // Hz, after calibration
	prescaler    = 256      // of Timer0

	// Timer0Period is the only period, in nanoseconds, that can be used to
	// configure machine.Timer0 for PWM without breaking USB.
	Timer0Period = 4096000
)

// Values of Request.Type&TypeMask.
const (
	TypeMask     = 0x60
	TypeStandard = 0x00
	TypeClass    = 0x20
	TypeVendor   = 0x40
)

// HID class requests.
const (
	HIDGetReport = 0x01
	HIDGetIdle   = 0x02
	HIDSetReport = 0x09
	HIDSetIdle   = 0x0a
)

// Request is a USB control request, as passed to usbFunctionSetup:
//
//	//export usbFunctionSetup
//	func usbFunctionSetup(rq *vusb.Request) uint8
//
// This function returns the number of bytes to send back to the host, after
// setting the data to send with [Reply]. It is called from [Poll], not from an
// interrupt.
//
// The 16-bit fields are split in a low and a high byte.
type Request struct {
	Type     uint8
	Request  uint8
	ValueLo  uint8
	ValueHi  uint8
	IndexLo  uint8
	IndexHi  uint8
	LengthLo uint8
	LengthHi uint8
}

//export vusbInit
func vusbInit()

//export vusbConnect
func vusbConnect()

//export vusbDisconnect
func vusbDisconnect()

//export vusbInterruptIsReady
func vusbInterruptIsReady() uint8

//export usbPoll
func usbPoll()

//export usbSetInterrupt
func usbSetInterrupt(data *byte, length uint8)

//export vusbInterrupt3IsReady
func vusbInterrupt3IsReady() uint8

//export usbSetInterrupt3
func usbSetInterrupt3(data *byte, length uint8)

//export vusbReplyFlash
func vusbReplyFlash(data *byte)

//export vusbPauseReceive
func vusbPauseReceive()

//export vusbResumeReceive
func vusbResumeReceive()

//go:extern usbMsgPtr
var usbMsgPtr *byte

//go:extern usbConfiguration
var usbConfiguration uint8

// The clock behind time.Now and time.Sleep, in nanoseconds.
//
//go:extern runtime.ticksCount
var ticksCount int64

// vusbTick is called from the timer interrupt in clock.c, every 256 ticks of
// Timer0. The main program can't observe a half updated clock, because the
// runtime reads it with interrupts disabled.
//
//export vusbTick
func vusbTick() {
	const nanoseconds = prescaler * 256 * 1000000 / (cpuFrequency / 1000)
	clock := (*uint64)(unsafe.Pointer(&ticksCount))
	volatile.StoreUint64(clock, volatile.LoadUint64(clock)+nanoseconds)
}

// Configure starts the USB driver and makes the host (re-)enumerate the
// device. It blocks for about 250ms.
//
// The oscillator is tuned to 16.5MHz while enumerating.
func Configure() {
	// Replace the timer interrupt of the runtime, see clock.c.
	avr.TIMSK.ClearBits(avr.TIMSK_TOIE0)
	avr.TCCR0B.Set(avr.TCCR0B_CS02) // clk/256
	avr.TIMSK.SetBits(avr.TIMSK_OCIE0A)

	// The bootloader may have left the device connected. Pretend to be
	// unplugged for long enough for the host to notice.
	vusbDisconnect()
	DelayFunc(250, nil)
	vusbConnect()
	vusbInit()
}

// Disconnect makes the host think that the device has been unplugged. Use
// Configure to connect it again.
func Disconnect() {
	vusbDisconnect()
}

// Poll handles pending USB requests. It must be called at least every 50ms.
func Poll() {
	usbPoll()
}

// Delay waits for the given number of milliseconds while handling USB
// requests.
func Delay(ms uint16) {
	DelayFunc(ms, Poll)
}

// DelayFunc waits for the given number of milliseconds while continuously
// calling poll, which must return within 3ms. It may be nil.
func DelayFunc(ms uint16, poll func()) {
	// Count Timer0 ticks in units that make a millisecond a whole number.
	const (
		perTick        = 128
		perMillisecond = cpuFrequency / 1000 * perTick / prescaler
	)
	var elapsed uint16
	last := avr.TCNT0.Get()
	for ms != 0 {
		if poll != nil {
			poll()
		}
		now := avr.TCNT0.Get()
		elapsed += uint16(now-last) * perTick
		last = now
		for elapsed >= perMillisecond && ms != 0 {
			elapsed -= perMillisecond
			ms--
		}
	}
}

// Configured returns whether the host has finished enumerating the device.
func Configured() bool {
	return volatile.LoadUint8(&usbConfiguration) != 0
}

// Reply sets the data to send in response to a control request. The data is
// sent after usbFunctionSetup returns, so it must point to a global.
func Reply(data *byte) {
	usbMsgPtr = data
}

// ReplyFlash is like Reply, but for data that is stored in flash.
func ReplyFlash(data *byte) {
	vusbReplyFlash(data)
}

// PauseReceive makes the host wait before sending more data. This also delays
// control requests, so it shouldn't take long. It can only be called from
// usbFunctionWriteOut.
func PauseReceive() {
	vusbPauseReceive()
}

// ResumeReceive undoes the effect of PauseReceive.
func ResumeReceive() {
	vusbResumeReceive()
}

// InterruptReady returns whether the previous report passed to SendInterrupt
// has been sent.
func InterruptReady() bool {
	return vusbInterruptIsReady() != 0
}

// SendInterrupt queues a report of up to 8 bytes on IN endpoint 1. It
// replaces the previous report if that has not been sent yet.
func SendInterrupt(data *byte, length uint8) {
	usbSetInterrupt(data, length)
}

// Interrupt3Ready is like InterruptReady, but for IN endpoint 3.
func Interrupt3Ready() bool {
	return vusbInterrupt3IsReady() != 0
}

// SendInterrupt3 is like SendInterrupt, but for IN endpoint 3.
func SendInterrupt3(data *byte, length uint8) {
	usbSetInterrupt3(data, length)
}
