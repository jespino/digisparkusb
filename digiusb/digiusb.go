//go:build attiny85 || !baremetal

// Package digiusb exchanges bytes with a host computer over USB. It is a port
// of the DigiUSB library for Arduino and speaks the same protocol, so it works
// with the existing DigiUSB host programs.
//
// None of the functions return an error value, because the type information
// needed for that takes almost 100 of the 512 bytes of RAM.
package digiusb

import (
	"github.com/jespino/digisparkusb/internal/ring"
	"github.com/jespino/digisparkusb/vusb"
)

import "C"

// BufferSize is the size of the receive and transmit buffers. Each can hold
// one byte less than this.
const BufferSize = ring.Size

var (
	rx, tx ring.Buffer
	reply  byte
)

// Begin connects the device to the host.
func Begin() {
	vusb.Configure()
}

// Refresh handles pending USB requests. It must be called at least every 50ms,
// unless the program is waiting in Delay.
func Refresh() {
	vusb.Poll()
}

// Delay waits for the given number of milliseconds while handling USB
// requests.
func Delay(ms uint16) {
	vusb.Delay(ms)
}

// Available returns the number of received bytes that can be read.
func Available() int {
	return int(rx.Used())
}

// TxRemaining returns the number of bytes that can be written before the
// transmit buffer is full.
func TxRemaining() int {
	return int(tx.Free())
}

// ReadByte returns the next received byte. If there is none, ok is false.
func ReadByte() (c byte, ok bool) {
	if rx.Used() == 0 {
		return 0, false
	}
	return rx.Get(), true
}

// WriteByte queues a byte to be read by the host. It returns false if the byte
// was dropped because the transmit buffer is full.
func WriteByte(c byte) bool {
	return tx.Put(c)
}

// Write queues data to be read by the host and returns the number of bytes
// queued. It never blocks: data that doesn't fit in the transmit buffer is
// dropped.
func Write(data []byte) int {
	for i, c := range data {
		if !tx.Put(c) {
			return i
		}
	}
	return len(data)
}

// WriteString is like Write, but accepts a string.
func WriteString(s string) int {
	for i := 0; i < len(s); i++ {
		if !tx.Put(s[i]) {
			return i
		}
	}
	return len(s)
}

// The host reads and writes one byte per control transfer: GET_REPORT returns
// the next byte (or nothing), SET_REPORT passes a byte in the wIndex field.
//
//export usbFunctionSetup
func usbFunctionSetup(rq *vusb.Request) uint8 {
	if rq.Type&vusb.TypeMask != vusb.TypeClass {
		return 0
	}
	switch rq.Request {
	case vusb.HIDGetReport:
		if tx.Used() != 0 {
			reply = tx.Get()
			vusb.Reply(&reply)
			return 1
		}
	case vusb.HIDSetReport:
		rx.Put(rq.IndexLo)
	}
	return 0
}
