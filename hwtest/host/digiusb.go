//go:build linux && !baremetal

package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/jespino/digisparkusb/internal/digiusbhost"
)

// These match the commands in hwtest/digiusb.
const (
	cmdBootloader = 0xff
	cmdStats      = 0xfe
	cmdSleep      = 0xfd
	cmdDelay      = 0xfc
	cmdPWM        = 0xfb
)

// receive waits for a byte from the device.
func receive(dev *digiusbhost.Device, timeout time.Duration) (byte, error) {
	deadline := time.Now().Add(timeout)
	for {
		c, ok, err := dev.Receive()
		if err != nil || ok {
			return c, err
		}
		if time.Now().After(deadline) {
			return 0, errors.New("timeout waiting for data")
		}
	}
}

// interval sends a command that replies twice and returns the time in between.
func interval(dev *digiusbhost.Device, cmd byte) (time.Duration, error) {
	if err := dev.Send(cmd); err != nil {
		return 0, err
	}
	if c, err := receive(dev, time.Second); err != nil || c != 1 {
		return 0, fmt.Errorf("unexpected first reply %d, error %v", c, err)
	}
	start := time.Now()
	if c, err := receive(dev, 3*time.Second); err != nil || c != 2 {
		return 0, fmt.Errorf("unexpected second reply %d, error %v", c, err)
	}
	return time.Since(start), nil
}

// enterBootloader makes the digiusb or cdc test firmware return to the
// bootloader. It does nothing if neither of them is running.
func enterBootloader() error {
	if port, err := openCDC(); err == nil {
		port.Write([]byte{cdcBootloader})
		time.Sleep(100 * time.Millisecond)
		port.Close()
		return nil
	}
	dev, err := digiusbhost.Open()
	if err != nil {
		return nil
	}
	defer dev.Close()
	dev.Send(cmdBootloader) // may fail, as the device resets immediately
	return nil
}

func testDigiUSB() error {
	var dev *digiusbhost.Device
	err := retry(15*time.Second, func() (err error) {
		dev, err = digiusbhost.Open()
		return err
	})
	if err != nil {
		return err
	}
	defer dev.Close()
	check(true, "device enumerated")

	// Echo every possible data byte.
	const rounds = 8
	start := time.Now()
	wrong := 0
	for i := 0; i < rounds*cmdPWM; i++ {
		want := byte(i % cmdPWM)
		if err := dev.Send(want); err != nil {
			return fmt.Errorf("send byte %d: %w", i, err)
		}
		got, err := receive(dev, time.Second)
		if err != nil {
			return fmt.Errorf("receive byte %d: %w", i, err)
		}
		if got != want {
			wrong++
		}
	}
	check(wrong == 0, "echo: %d bytes, %d wrong, %v", rounds*cmdPWM, wrong, time.Since(start).Round(time.Millisecond))

	// Fill the buffers to check that they wrap around correctly.
	const burst = 60
	for i := 0; i < burst; i++ {
		if err := dev.Send(byte(i)); err != nil {
			return err
		}
	}
	wrong = 0
	for i := 0; i < burst; i++ {
		if c, err := receive(dev, time.Second); err != nil || c != byte(i) {
			wrong++
		}
	}
	check(wrong == 0, "burst: %d bytes, %d wrong", burst, wrong)

	// Longer transfers, with bit stuffing in some of the packets.
	const transfers = 3000
	errs := 0
	var descriptor [34]byte
	for i := 0; i < transfers; i++ {
		n, err := dev.Control(0x80, 0x06, 0x0200, 0, descriptor[:])
		if err != nil || n != len(descriptor) || descriptor[0] != 9 || descriptor[33] != 10 {
			errs++
		}
	}
	check(errs == 0, "descriptor reads: %d transfers, %d errors", transfers, errs)

	d, err := interval(dev, cmdDelay)
	if err != nil {
		return err
	}
	check(d > 980*time.Millisecond && d < 1020*time.Millisecond, "digiusb.Delay(1000) took %v", d.Round(time.Millisecond))
	d, err = interval(dev, cmdSleep)
	if err != nil {
		return err
	}
	check(d > 55*time.Millisecond && d < 75*time.Millisecond, "Delay(20) and time.Sleep(40ms) took %v", d.Round(time.Millisecond))

	// Keep the device busy during the PWM measurement.
	if err := dev.Send(cmdPWM); err != nil {
		return err
	}
	errs = 0
	for start := time.Now(); time.Since(start) < 1100*time.Millisecond; {
		if n, err := dev.Control(0x80, 0x06, 0x0200, 0, descriptor[:]); err != nil || n != len(descriptor) {
			errs++
		}
	}
	var pwm [3]byte
	for i := range pwm {
		if pwm[i], err = receive(dev, time.Second); err != nil {
			return err
		}
	}
	periods := int(pwm[0])<<8 | int(pwm[1])
	check(periods >= 245 && periods <= 258 && pwm[2] >= 23 && pwm[2] <= 27 && errs == 0,
		"PWM on Timer0: %d Hz, %d%% duty cycle, %d USB errors", periods, pwm[2], errs)

	if err := dev.Send(cmdStats); err != nil {
		return err
	}
	osccal, err := receive(dev, time.Second)
	if err != nil {
		return err
	}
	free, err := receive(dev, time.Second)
	if err != nil {
		return err
	}
	check(free >= 16, "OSCCAL %#02x, %d bytes of stack never used", osccal, free)

	dev.Send(cmdBootloader) // may fail, as the device resets immediately
	return nil
}
