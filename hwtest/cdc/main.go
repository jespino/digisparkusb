// This is the firmware for the cdc hardware test, see hwtest/host.
//
// It echoes all bytes, except for the commands listed below.
package main

import (
	"github.com/jespino/digisparkusb/cdc"
	"github.com/jespino/digisparkusb/hwtest/bootloader"
)

const (
	cmdBootloader = 0xff // restart in the bootloader
	cmdBurst      = 0xfe // send 4096 bytes, counting from 0 to 255
	cmdPause      = 0xfd // stop reading for a while
	cmdStats      = 0xfc // reply with the number of unused stack bytes
)

func main() {
	bootloader.MarkStack()
	cdc.Begin()
	for {
		cdc.Refresh()
		c, ok := cdc.ReadByte()
		if !ok {
			continue
		}
		switch c {
		case cmdBootloader:
			bootloader.Enter()
		case cmdBurst:
			for i := 0; i < 4096; i++ {
				cdc.WriteByte(byte(i))
			}
		case cmdPause:
			cdc.Delay(300)
		case cmdStats:
			cdc.WriteByte(bootloader.UnusedStack())
		default:
			cdc.WriteByte(c)
		}
	}
}
