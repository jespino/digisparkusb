# digisparkusb

USB for the [Digispark](http://digistump.com/products/1) (ATtiny85) in
[TinyGo](https://tinygo.org). The ATtiny85 has no USB hardware: the USB signals
are generated in software by [V-USB](https://www.obdev.at/vusb/).

This is a port of the Digistump libraries for Arduino:

| Package    | Arduino library | Purpose                                      |
|------------|-----------------|----------------------------------------------|
| `digiusb`  | DigiUSB         | exchange bytes with a program on the host    |
| `cdc`      | DigiCDC         | act as a serial port (Linux, see below)      |
| `keyboard` | DigiKeyboard    | act as a USB keyboard                        |
| `mouse`    | DigiMouse       | act as a USB mouse                           |
| `joystick` | DigiJoystick    | act as a USB game controller                 |
| `vusb`     | V-USB           | the driver, to implement other devices       |

`digiusb` uses the same USB IDs and protocol as the original.

## Usage

```go
package main

import "github.com/jespino/digisparkusb/keyboard"

func main() {
	keyboard.Begin()
	for {
		keyboard.Delay(5000)
		keyboard.WriteString("Hello Digispark!\n")
	}
}
```

Upload it with the [micronucleus](https://github.com/micronucleus/micronucleus)
command line tool installed, and plug in the board when asked to:

    tinygo flash -target=digispark .

On Linux, install the udev rules first to get access to the board:

    sudo cp udev/70-digispark.rules /etc/udev/rules.d/
    sudo udevadm control --reload-rules

See [examples](examples) for more. The `echo` example goes together with a
terminal for the host (Linux only):

    go run ./cmd/digiusb-term

## Things to know

- **Only one device per program.** Importing more than one of `digiusb`, `cdc`,
  `keyboard`, `mouse` and `joystick` results in linker errors.
- **Keep handling USB requests.** Call `Refresh`/`Update` at least every 50ms,
  and wait using the `Delay` function of the package. `time.Sleep` works, with a
  resolution of 4ms, but doesn't handle USB requests.
- **Don't disable interrupts for more than 3µs.** This includes the time spent
  in interrupt handlers. USB packets get lost otherwise.
- **P3 and P4 are the USB pins** and can't be used for anything else.
- **Timer0 is in use.** PWM on Timer0 needs `Period: vusb.Timer0Period` and must
  be configured after `Begin`, see the `pwm` example. Timer1 is free.
- **RAM is scarce.** TinyGo stores string constants in RAM. The examples use 200
  to 370 of the 512 bytes, which includes 128 bytes of stack.
- The CPU runs at 16.5MHz, not the 16MHz reported by `machine.CPUFrequency`. The
  oscillator is calibrated using the USB signal.

### Serial port

The `cdc` package needs bulk endpoints, which the USB specification doesn't allow
in low-speed devices. Linux accepts them anyway: the port shows up as
`/dev/ttyACM0` and transfers about 8 kB/s in each direction. Other operating
systems have not been tested and may refuse the device; `digiusb` is the portable
alternative.

Programs must keep reading the data that they receive. When the receive buffer is
full the host has to wait, and that blocks all other USB requests as well.

## Development

`hwtest/run.sh` tests all packages on a real board, in about two minutes.

The files `vusb/usbdrv.[ch]`, `vusb/oddebug.h` and `vusb/asm` are unmodified
copies from V-USB. TinyGo can't build assembly files in packages, so
`tools/genasm.sh` converts them to `vusb/usbdrvasm.c`. Run it after changing
`vusb/asm` or `vusb/usbconfig.h`.

## License

GNU GPL version 2 or version 3, at your choice, like V-USB. See
[LICENSE](LICENSE). This also applies to the programs that use this library when
you distribute them.
