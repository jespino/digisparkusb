// This is the firmware for the digiusb hardware test, see hwtest/host.
//
// It echoes all bytes, except for the commands listed below.
package main

import (
	"device/avr"
	"runtime/volatile"
	"time"
	"unsafe"

	"github.com/jespino/digisparkusb/digiusb"
	"github.com/jespino/digisparkusb/hwtest/bootloader"
)

const (
	cmdBootloader = 0xff // restart in the bootloader
	cmdStats      = 0xfe // reply with OSCCAL and the number of unused stack bytes
	cmdSleep      = 0xfd // reply before and after a time.Sleep of 40ms
	cmdDelay      = 0xfc // reply before and after a Delay of 1000ms
)

const (
	stackBottom = 0x60
	stackFill   = 0xa5
)

func stackByte(addr uintptr) *volatile.Register8 {
	return (*volatile.Register8)(unsafe.Pointer(addr))
}

func main() {
	// Mark the part of the stack that is not in use yet.
	sp := uintptr(avr.SPL.Get()) - 8
	for addr := uintptr(stackBottom); addr < sp; addr++ {
		stackByte(addr).Set(stackFill)
	}

	digiusb.Begin()
	for {
		digiusb.Refresh()
		c, ok := digiusb.ReadByte()
		if !ok {
			continue
		}
		switch c {
		case cmdBootloader:
			bootloader.Enter()
		case cmdStats:
			free := byte(0)
			for stackByte(stackBottom+uintptr(free)).Get() == stackFill {
				free++
			}
			digiusb.WriteByte(avr.OSCCAL.Get())
			digiusb.WriteByte(free)
		case cmdSleep:
			digiusb.WriteByte(1)
			digiusb.Delay(20) // let the host fetch the reply
			time.Sleep(40 * time.Millisecond)
			digiusb.WriteByte(2)
		case cmdDelay:
			digiusb.WriteByte(1)
			digiusb.Delay(1000)
			digiusb.WriteByte(2)
		default:
			digiusb.WriteByte(c)
		}
	}
}
