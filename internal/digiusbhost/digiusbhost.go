//go:build linux && !baremetal

// Package digiusbhost talks to a Digispark running the digiusb package from a
// Linux host, using usbfs.
package digiusbhost

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"unsafe"
)

const (
	vendorID  = 0x16c0
	productID = 0x05df
	product   = "DigiUSB" // the IDs are shared between many different devices
)

// ErrNotFound is returned by Open when no device is connected.
var ErrNotFound = errors.New("no DigiUSB device found")

// Device is an open DigiUSB device.
type Device struct {
	f *os.File
}

func attribute(dir, name string) string {
	data, _ := os.ReadFile(filepath.Join(dir, name))
	return strings.TrimSpace(string(data))
}

// Open opens the first DigiUSB device.
func Open() (*Device, error) {
	dirs, err := filepath.Glob("/sys/bus/usb/devices/*")
	if err != nil {
		return nil, err
	}
	for _, dir := range dirs {
		if attribute(dir, "idVendor") != fmt.Sprintf("%04x", vendorID) ||
			attribute(dir, "idProduct") != fmt.Sprintf("%04x", productID) ||
			attribute(dir, "product") != product {
			continue
		}
		bus, err := strconv.Atoi(attribute(dir, "busnum"))
		if err != nil {
			return nil, err
		}
		dev, err := strconv.Atoi(attribute(dir, "devnum"))
		if err != nil {
			return nil, err
		}
		f, err := os.OpenFile(fmt.Sprintf("/dev/bus/usb/%03d/%03d", bus, dev), os.O_RDWR, 0)
		if err != nil {
			return nil, err
		}
		return &Device{f}, nil
	}
	return nil, ErrNotFound
}

// Close closes the device.
func (d *Device) Close() error {
	return d.f.Close()
}

// Control performs a control transfer and returns the number of bytes
// transferred.
func (d *Device) Control(requestType, request uint8, value, index uint16, data []byte) (int, error) {
	// struct usbdevfs_ctrltransfer
	transfer := struct {
		requestType, request uint8
		value, index, length uint16
		timeout              uint32
		data                 unsafe.Pointer
	}{requestType, request, value, index, uint16(len(data)), 1000, nil}
	if len(data) != 0 {
		transfer.data = unsafe.Pointer(&data[0])
	}
	// USBDEVFS_CONTROL is _IOWR('U', 0, struct usbdevfs_ctrltransfer)
	request32 := uintptr(3<<30 | unsafe.Sizeof(transfer)<<16 | 'U'<<8)
	n, _, errno := syscall.Syscall(syscall.SYS_IOCTL, d.f.Fd(), request32, uintptr(unsafe.Pointer(&transfer)))
	if errno != 0 {
		return 0, errno
	}
	return int(n), nil
}

// Receive reads one byte. If the device has nothing to send, ok is false.
func (d *Device) Receive() (c byte, ok bool, err error) {
	var buf [1]byte
	n, err := d.Control(0xa0, 0x01, 0, 0, buf[:]) // GET_REPORT
	return buf[0], n == 1, err
}

// Send writes one byte. The device silently drops it if its receive
// buffer is full.
func (d *Device) Send(c byte) error {
	_, err := d.Control(0x20, 0x09, 0, uint16(c), nil) // SET_REPORT
	return err
}
