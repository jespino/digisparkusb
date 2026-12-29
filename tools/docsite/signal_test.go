package main

import "testing"

func TestCRC16(t *testing.T) {
	// The standard check value of CRC-16/USB.
	if crc := crc16([]byte("123456789")); crc != 0xb4c8 {
		t.Errorf("got %#04x", crc)
	}
}

// decode is the inverse of encode. It fails if a stuffed bit is missing.
func decode(t *testing.T, fields []field) []byte {
	var data []byte
	last := line{dMinus: true}
	ones, n := 0, 0
	for _, f := range fields[:len(fields)-1] {
		for _, state := range f.bits {
			if state.dPlus == state.dMinus {
				t.Fatal("lines must be opposites")
			}
			bit := state == last
			last = state
			if ones == 6 {
				if bit {
					t.Fatal("missing stuffed bit")
				}
				ones = 0
				continue
			}
			if n%8 == 0 {
				data = append(data, 0)
			}
			if bit {
				data[n/8] |= 1 << (n % 8)
				ones++
			} else {
				ones = 0
			}
			n++
		}
	}
	return data
}

func TestEncode(t *testing.T) {
	for _, want := range []string{"\x80\xc3\x20\x0b", "\x80\xff\xff\xff\x00", "\x80\x3f\x7e\xfc"} {
		if got := decode(t, encode([]string{""}, [][]byte{[]byte(want)})); string(got) != want {
			t.Errorf("got %x, want %x", got, want)
		}
	}
}

func TestLetterH(t *testing.T) {
	data := decode(t, letterH())
	if len(data) != 6 || data[1] != 0xc3 || uint16(data[4])|uint16(data[5])<<8 != crc16(data[2:4]) {
		t.Errorf("invalid packet: %x", data)
	}
}
