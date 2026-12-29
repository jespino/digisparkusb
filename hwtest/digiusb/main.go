// This is the firmware for the digiusb hardware test, see hwtest/host.
//
// It echoes all bytes, except for the commands listed below.
package main

import (
	"device/avr"
	"machine"
	"time"

	"github.com/jespino/digisparkusb/digiusb"
	"github.com/jespino/digisparkusb/hwtest/bootloader"
	"github.com/jespino/digisparkusb/vusb"
)

const (
	cmdBootloader = 0xff // restart in the bootloader
	cmdStats      = 0xfe // reply with OSCCAL and the number of unused stack bytes
	cmdSleep      = 0xfd // reply before and after a time.Sleep of 40ms
	cmdDelay      = 0xfc // reply before and after a Delay of 1000ms
	cmdPWM        = 0xfb // measure a 25% PWM signal on P1 for a second
)

// measurePWM generates a signal using Timer0 while USB is active. It sends the
// number of periods in one second and the percentage of time the pin is high.
func measurePWM() {
	pwm := machine.Timer0
	pwm.Configure(machine.PWMConfig{Period: vusb.Timer0Period})
	channel, _ := pwm.Channel(machine.P1)
	pwm.Set(channel, pwm.Top()/4)

	avr.TCCR1.Set(avr.TCCR1_CS12 | avr.TCCR1_CS11 | avr.TCCR1_CS10) // clk/64
	periods, high, total = 0, 0, 0
	lastTime = avr.TCNT1.Get()
	vusb.DelayFunc(1000, samplePin)
	pwm.Set(channel, 0)
	digiusb.WriteByte(byte(periods >> 8))
	digiusb.WriteByte(byte(periods))
	digiusb.WriteByte(byte(high * 100 / total))
}

var (
	periods     uint16
	high, total uint32 // in Timer1 ticks
	lastTime    uint8
	wasHigh     bool
)

func samplePin() {
	digiusb.Refresh()
	isHigh := avr.PINB.HasBits(1 << 1)
	now := avr.TCNT1.Get()
	elapsed := uint32(now - lastTime)
	lastTime = now
	total += elapsed
	if isHigh {
		high += elapsed
		if !wasHigh {
			periods++
		}
	}
	wasHigh = isHigh
}

func main() {
	bootloader.MarkStack()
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
			digiusb.WriteByte(avr.OSCCAL.Get())
			digiusb.WriteByte(bootloader.UnusedStack())
		case cmdSleep:
			digiusb.WriteByte(1)
			digiusb.Delay(20) // let the host fetch the reply
			time.Sleep(40 * time.Millisecond)
			digiusb.WriteByte(2)
		case cmdDelay:
			digiusb.WriteByte(1)
			digiusb.Delay(1000)
			digiusb.WriteByte(2)
		case cmdPWM:
			measurePWM()
		default:
			digiusb.WriteByte(c)
		}
	}
}
