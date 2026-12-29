#!/bin/sh
# Runs the hardware tests on a Digispark connected to this computer.
#
#   hwtest/run.sh [digiusb] [cdc] [keyboard] [mouse] [joystick]
#
# Plug in the Digispark when asked to. That is needed only once: the test
# programs return to the bootloader when they are done. The board is empty
# afterwards.
#
# Requires Linux, the udev rules from this repository, and the micronucleus
# command line tool.
set -eu
cd "$(dirname "$0")/.."
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
[ $# -gt 0 ] || set -- digiusb cdc keyboard mouse joystick

go build -o "$tmp/host" ./hwtest/host &
for test in "$@"; do
	tinygo build -target=digispark -o "$tmp/$test.hex" "./hwtest/$test" &
done
wait

status=0
for test in "$@"; do
	echo "=== $test"
	"$tmp/host" bootloader # in case a test firmware is running
	"${MICRONUCLEUS:-micronucleus}" --timeout "${TIMEOUT:-60}" --run --no-ansi "$tmp/$test.hex"
	"$tmp/host" "$test" || status=1
done

# Don't leave a program behind that types or clicks when the board restarts.
echo "=== erase"
"$tmp/host" bootloader
"${MICRONUCLEUS:-micronucleus}" --timeout "${TIMEOUT:-60}" --erase-only --no-ansi
exit $status
