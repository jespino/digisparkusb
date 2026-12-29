//go:build attiny85 || !baremetal

// Package cdc makes the Digispark act as a USB serial port. It is a port of the
// DigiCDC library for Arduino.
//
// This violates the USB specification, which doesn't allow serial ports in
// low-speed devices such as the Digispark. It works on Linux, where the port is
// called /dev/ttyACM0 or similar. Other operating systems may refuse the
// device. Use package digiusb if that is a problem.
package cdc

import (
	"github.com/jespino/digisparkusb/internal/ring"
	"github.com/jespino/digisparkusb/vusb"
)

import "C"

// BufferSize is the size of the receive and transmit buffers. Each can hold
// one byte less than this.
const BufferSize = ring.Size

const packetSize = 8

// CDC class requests.
const (
	getLineCoding       = 0x21
	setControlLineState = 0x22
)

var (
	rx, tx ring.Buffer
	packet [packetSize]byte

	// The previous packet was a full one, so the host expects more data.
	unterminated bool

	// The host has opened the port (it has set the DTR signal).
	open bool

	// A SERIAL_STATE notification, which says that the DCD and DSR signals are
	// set. Some systems don't open the port without it. It is sent in two
	// packets, stateLeft is the number of packets still to be sent.
	state     = [10]byte{0: 0xa1, 1: 0x20, 6: 2, 8: 3}
	stateLeft uint8
)

//go:extern cdcLineCoding
var lineCoding byte

// Begin connects the serial port to the host.
func Begin() {
	vusb.Configure()
}

// End disconnects the serial port from the host.
func End() {
	vusb.Disconnect()
	open = false
	rx.Clear()
	tx.Clear()
}

// Refresh handles USB requests and transfers data. It must be called at least
// every 50ms, unless the program is waiting in Delay. The more often it is
// called, the faster data is transferred.
func Refresh() {
	vusb.Poll()

	if vusb.InterruptReady() {
		n := uint8(0)
		for n < packetSize && tx.Used() != 0 {
			packet[n] = tx.Get()
			n++
		}
		// The host waits for more data after a full packet. If there is none,
		// send an empty packet.
		if n != 0 || unterminated {
			vusb.SendInterrupt(&packet[0], n)
			unterminated = n == packetSize
		}
	}

	if stateLeft != 0 && vusb.Interrupt3Ready() {
		if stateLeft == 2 {
			vusb.SendInterrupt3(&state[0], 8)
		} else {
			vusb.SendInterrupt3(&state[8], 2)
		}
		stateLeft--
	}
}

// Delay waits for the given number of milliseconds while calling Refresh.
func Delay(ms uint16) {
	vusb.DelayFunc(ms, Refresh)
}

// Connected returns whether a program on the host has opened the serial port.
func Connected() bool {
	return open
}

// Available returns the number of received bytes that can be read.
func Available() int {
	return int(rx.Used())
}

// ReadByte returns the next received byte. If there is none, ok is false.
//
// The host has to wait when the receive buffer is full. That also blocks other
// USB requests, so programs should read all data, even if they don't need it.
func ReadByte() (c byte, ok bool) {
	if rx.Used() == 0 {
		return 0, false
	}
	c = rx.Get()
	resume()
	return c, true
}

// Peek is like ReadByte, but doesn't remove the byte from the receive buffer.
func Peek() (c byte, ok bool) {
	if rx.Used() == 0 {
		return 0, false
	}
	return rx.Peek(), true
}

// Flush discards all received data that has not been read.
func Flush() {
	rx.Clear()
	resume()
}

// resume lets the host send data if there is room for another packet.
func resume() {
	if rx.Free() >= packetSize {
		vusb.ResumeReceive()
	}
}

// WriteByte sends a byte to the host. If the transmit buffer is full, it waits
// as long as the port is open. Otherwise the byte is dropped and it returns
// false.
func WriteByte(c byte) bool {
	for !tx.Put(c) {
		if !open {
			return false
		}
		Refresh()
	}
	return true
}

// Write sends data to the host and returns the number of bytes that were not
// dropped. See WriteByte.
func Write(data []byte) int {
	for i, c := range data {
		if !WriteByte(c) {
			return i
		}
	}
	return len(data)
}

// WriteString is like Write, but accepts a string.
func WriteString(s string) int {
	for i := 0; i < len(s); i++ {
		if !WriteByte(s[i]) {
			return i
		}
	}
	return len(s)
}

//export usbFunctionSetup
func usbFunctionSetup(rq *vusb.Request) uint8 {
	if rq.Type&vusb.TypeMask != vusb.TypeClass {
		return 0
	}
	switch rq.Request {
	case getLineCoding:
		vusb.ReplyFlash(&lineCoding)
		return 7
	case setControlLineState:
		open = rq.ValueLo&1 != 0
		stateLeft = 2
	}
	return 0
}

//export usbFunctionWriteOut
func usbFunctionWriteOut(data *[packetSize]byte, length uint8) {
	for i := uint8(0); i < length && i < packetSize; i++ {
		rx.Put(data[i])
	}
	if rx.Free() < packetSize {
		vusb.PauseReceive()
	}
}
