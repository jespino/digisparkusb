//go:build linux && !baremetal

package main

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

// These match the commands in hwtest/cdc.
const (
	cdcBootloader = 0xff
	cdcBurst      = 0xfe
	cdcPause      = 0xfd
	cdcStats      = 0xfc
)

// openCDC opens the serial port of the Digispark in raw mode.
func openCDC() (*os.File, error) {
	ttys, _ := filepath.Glob("/sys/class/tty/ttyACM*")
	for _, tty := range ttys {
		uevent, _ := os.ReadFile(filepath.Join(tty, "device/uevent"))
		if !strings.Contains(string(uevent), "PRODUCT=16d0/87e/") {
			continue
		}
		fd, err := syscall.Open(filepath.Join("/dev", filepath.Base(tty)), syscall.O_RDWR|syscall.O_NOCTTY|syscall.O_NONBLOCK, 0)
		if err != nil {
			return nil, err
		}
		var t syscall.Termios
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCGETS, uintptr(unsafe.Pointer(&t))); errno != 0 {
			syscall.Close(fd)
			return nil, errno
		}
		t.Iflag, t.Oflag, t.Lflag = 0, 0, 0
		t.Cflag = t.Cflag&^(syscall.CSIZE|syscall.PARENB) | syscall.CS8 | syscall.CREAD | syscall.CLOCAL
		t.Cc[syscall.VMIN], t.Cc[syscall.VTIME] = 1, 0
		if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, uintptr(fd), syscall.TCSETS, uintptr(unsafe.Pointer(&t))); errno != 0 {
			syscall.Close(fd)
			return nil, errno
		}
		return os.NewFile(uintptr(fd), tty), nil
	}
	return nil, errors.New("no Digispark serial port found")
}

// readFull reads n bytes. It returns less if no data arrives for a second.
func readFull(port *os.File, n int) []byte {
	var data []byte
	buf := make([]byte, 256)
	for len(data) < n {
		port.SetReadDeadline(time.Now().Add(time.Second))
		m, err := port.Read(buf)
		data = append(data, buf[:m]...)
		if err != nil {
			break
		}
	}
	return data
}

func counting(n int) []byte {
	data := make([]byte, n)
	for i := range data {
		data[i] = byte(i)
	}
	return data
}

func rate(n int, start time.Time) string {
	return fmt.Sprintf("%.0f bytes/s", float64(n)/time.Since(start).Seconds())
}

func testCDC() error {
	var port *os.File
	err := retry(15*time.Second, func() (err error) {
		port, err = openCDC()
		return err
	})
	if err != nil {
		return err
	}
	defer func() { port.Close() }()
	check(true, "device enumerated as %s", filepath.Base(port.Name()))

	// Echo, with writes of every length around the packet size.
	wrong := 0
	for n := 1; n <= 40; n++ {
		want := counting(n)
		port.Write(want)
		if got := readFull(port, n); !bytes.Equal(got, want) {
			wrong++
		}
	}
	check(wrong == 0, "echo: writes of 1 to 40 bytes, %d wrong", wrong)

	// Send and receive at the same time.
	want := bytes.Repeat(counting(cdcStats), 32)
	start := time.Now()
	go port.Write(want)
	got := readFull(port, len(want))
	check(bytes.Equal(got, want), "simultaneous echo: %d of %d bytes, %s", len(got), len(want), rate(len(got), start))

	start = time.Now()
	port.Write([]byte{cdcBurst})
	got = readFull(port, 4096)
	check(bytes.Equal(got, counting(4096)), "device to host: %d of 4096 bytes, %s", len(got), rate(len(got), start))

	// The device must make the host wait if it doesn't read.
	want = counting(250)
	port.Write(append([]byte{cdcPause}, want...))
	got = readFull(port, len(want))
	check(bytes.Equal(got, want), "flow control: %d of %d bytes", len(got), len(want))

	wrong = 0
	for i := 0; i < 20; i++ {
		port.Close()
		if port, err = openCDC(); err != nil {
			return fmt.Errorf("reopen port: %w", err)
		}
		want := []byte(fmt.Sprintf("reopened %d", i))
		port.Write(want)
		if !bytes.Equal(readFull(port, len(want)), want) {
			wrong++
		}
	}
	check(wrong == 0, "reopen port: 20 times, %d wrong", wrong)

	port.Write([]byte{cdcStats})
	if got = readFull(port, 1); len(got) != 1 {
		return errors.New("no reply to stats command")
	}
	check(got[0] >= 16, "%d bytes of stack never used", got[0])

	port.Write([]byte{cdcBootloader})
	time.Sleep(100 * time.Millisecond)
	return nil
}
