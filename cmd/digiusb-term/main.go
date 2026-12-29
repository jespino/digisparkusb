//go:build linux && !baremetal

// Command digiusb-term connects the terminal to a Digispark that is running a
// program which uses the digiusb package.
package main

import (
	"fmt"
	"io"
	"os"
	"time"

	"github.com/jespino/digisparkusb/internal/digiusbhost"
)

func main() {
	dev, err := digiusbhost.Open()
	if err != nil {
		fmt.Fprintln(os.Stderr, "digiusb-term:", err)
		os.Exit(1)
	}
	defer dev.Close()

	input := make(chan byte)
	go readInput(input)
	if err := run(dev, input); err != nil {
		fmt.Fprintln(os.Stderr, "digiusb-term:", err)
		os.Exit(1)
	}
}

func readInput(input chan<- byte) {
	defer close(input)
	buf := make([]byte, 256)
	for {
		n, err := os.Stdin.Read(buf)
		for _, c := range buf[:n] {
			input <- c
		}
		if err != nil {
			if err != io.EOF {
				fmt.Fprintln(os.Stderr, "digiusb-term:", err)
			}
			return
		}
	}
}

// run copies data in both directions. After the end of the input it continues
// until the device has been silent for a second.
func run(dev *digiusbhost.Device, input <-chan byte) error {
	lastData := time.Now()
	for {
		c, ok, err := dev.Receive()
		if err != nil {
			return err
		}
		if ok {
			os.Stdout.Write([]byte{c})
			lastData = time.Now()
			continue // drain the device before sending more
		}
		select {
		case c, open := <-input:
			if open {
				if err := dev.Send(c); err != nil {
					return err
				}
				lastData = time.Now()
				continue
			}
			if time.Since(lastData) > time.Second {
				return nil
			}
			time.Sleep(10 * time.Millisecond)
		case <-time.After(10 * time.Millisecond):
		}
	}
}
