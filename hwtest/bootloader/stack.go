//go:build attiny85

package bootloader

import (
	"device/avr"
	"runtime/volatile"
	"unsafe"
)

const (
	stackBottom = 0x60
	stackFill   = 0xa5
)

func stackByte(addr uintptr) *volatile.Register8 {
	return (*volatile.Register8)(unsafe.Pointer(addr))
}

// MarkStack fills the part of the stack that is not in use yet. Call it at the
// start of the program.
func MarkStack() {
	sp := uintptr(avr.SPL.Get()) - 8
	for addr := uintptr(stackBottom); addr < sp; addr++ {
		stackByte(addr).Set(stackFill)
	}
}

// UnusedStack returns the number of stack bytes that have not been used since
// the call to MarkStack.
func UnusedStack() byte {
	free := byte(0)
	for stackByte(stackBottom+uintptr(free)).Get() == stackFill {
		free++
	}
	return free
}
