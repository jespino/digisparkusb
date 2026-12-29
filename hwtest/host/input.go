//go:build linux && !baremetal

package main

import (
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const (
	evKey = 1
	evRel = 2

	keyLeftShift  = 42
	keyRightShift = 54
)

type event struct {
	typ, code uint16
	value     int32
}

// readEvents opens the input device with the given product ID and grabs it, so
// that the events don't reach any other program. It returns all key and
// movement events until the device disconnects.
func readEvents(product string) ([]event, error) {
	var f *os.File
	err := retry(15*time.Second, func() error {
		dirs, _ := filepath.Glob("/sys/class/input/event*")
		for _, dir := range dirs {
			v, _ := os.ReadFile(filepath.Join(dir, "device/id/vendor"))
			p, _ := os.ReadFile(filepath.Join(dir, "device/id/product"))
			if strings.TrimSpace(string(v)) == "16c0" && strings.TrimSpace(string(p)) == product {
				var err error
				f, err = os.Open(filepath.Join("/dev/input", filepath.Base(dir)))
				return err
			}
		}
		return fmt.Errorf("no input device 16c0:%s", product)
	})
	if err != nil {
		return nil, err
	}
	defer f.Close()
	const eviocgrab = 0x40044590
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), eviocgrab, 1); errno != 0 {
		return nil, fmt.Errorf("grab input device: %w", errno)
	}
	check(true, "device enumerated")

	var events []event
	timeSize := 2 * (32 << (^uint(0) >> 63)) / 8 // struct timeval
	buf := make([]byte, timeSize+8)
	for {
		if _, err := f.Read(buf); err != nil {
			return events, nil // disconnected
		}
		e := buf[timeSize:]
		ev := event{
			typ:   binary.NativeEndian.Uint16(e),
			code:  binary.NativeEndian.Uint16(e[2:]),
			value: int32(binary.NativeEndian.Uint32(e[4:])),
		}
		if ev.typ == evKey && ev.value != 2 || ev.typ == evRel && ev.code < 9 {
			events = append(events, ev) // ignore autorepeat and high resolution scrolling
		}
	}
}

// The characters produced by the Linux key codes on a US keyboard, without and
// with shift.
var keymaps = [2]map[uint16]byte{makeKeymap(
	"1234567890-=", "qwertyuiop[]\n", "asdfghjkl;'`", "\\zxcvbnm,./"), makeKeymap(
	"!@#$%^&*()_+", "QWERTYUIOP{}\n", "ASDFGHJKL:\"~", "|ZXCVBNM<>?")}

func makeKeymap(rows ...string) map[uint16]byte {
	keymap := map[uint16]byte{57: ' '}
	for i, first := range []uint16{2, 16, 30, 43} {
		for j, c := range []byte(rows[i]) {
			keymap[first+uint16(j)] = c
		}
	}
	return keymap
}

func testKeyboard() error {
	events, err := readEvents("27db")
	if err != nil {
		return err
	}
	var got []byte
	shift, down := 0, 0
	for _, e := range events {
		switch {
		case e.typ != evKey:
		case e.code == keyLeftShift || e.code == keyRightShift:
			shift = int(e.value)
		case e.value == 1:
			got = append(got, keymaps[shift][e.code])
			down++
		default:
			down--
		}
	}
	var want []byte
	for c := byte(' '); c <= '~'; c++ {
		want = append(want, c)
	}
	want = append(want, '\n')
	check(string(got) == string(want), "typed %q", got)
	check(down == 0 && shift == 0, "all keys released")
	return nil
}

func testMouse() error {
	events, err := readEvents("27da")
	if err != nil {
		return err
	}
	const x, y, wheel, left, right, middle = 0, 1, 8, 0x110, 0x111, 0x112
	want := []event{
		{evRel, x, 10},
		{evRel, y, -20},
		{evRel, x, -127}, {evRel, y, 127},
		{evRel, wheel, -3},
		{evKey, left, 1}, {evKey, left, 0},
		{evKey, right, 1}, {evKey, right, 0},
		{evKey, middle, 1}, {evKey, middle, 0},
	}
	check(fmt.Sprint(events) == fmt.Sprint(want), "events (type, code, value): %v", events)
	return nil
}
