//go:build linux && !baremetal

// Command host is the PC side of the hardware tests. Run it, using
// hwtest/run.sh, while the matching firmware is starting.
package main

import (
	"fmt"
	"os"
	"time"
)

var failed bool

func check(ok bool, format string, args ...any) {
	status := "ok  "
	if !ok {
		status = "FAIL"
		failed = true
	}
	fmt.Printf("%s  %s\n", status, fmt.Sprintf(format, args...))
}

func main() {
	tests := map[string]func() error{
		"bootloader": enterBootloader,
		"cdc":        testCDC,
		"digiusb":    testDigiUSB,
		"joystick":   testJoystick,
		"keyboard":   testKeyboard,
		"mouse":      testMouse,
	}
	if len(os.Args) != 2 || tests[os.Args[1]] == nil {
		fmt.Fprintln(os.Stderr, "usage: host bootloader|cdc|digiusb|joystick|keyboard|mouse")
		os.Exit(2)
	}
	if err := tests[os.Args[1]](); err != nil {
		check(false, "%v", err)
	}
	if failed {
		os.Exit(1)
	}
}

// retry calls f until it succeeds or the timeout expires.
func retry(timeout time.Duration, f func() error) error {
	deadline := time.Now().Add(timeout)
	for {
		err := f()
		if err == nil || time.Now().After(deadline) {
			return err
		}
		time.Sleep(20 * time.Millisecond)
	}
}
