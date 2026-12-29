package main

import (
	"fmt"
	"html/template"
	"strings"
)

const bitRate = 1500000 // low-speed USB, in bits per second

// line is the state of the two USB data lines during one bit.
type line struct {
	dPlus, dMinus bool
}

// field is a part of a packet.
type field struct {
	Name string
	bits []line
}

// encode returns the signals of a packet with the given contents, following
// chapter 7.1 and 8.3 of the USB 2.0 specification.
func encode(names []string, contents [][]byte) []field {
	idle := line{dMinus: true} // for low-speed devices
	state := idle
	ones := 0
	var fields []field
	send := func(bit bool, f *field) {
		if !bit { // NRZI: a zero is a change, a one is no change
			state = line{!state.dPlus, !state.dMinus}
		}
		f.bits = append(f.bits, state)
	}
	for i, data := range contents {
		f := field{Name: names[i]}
		for _, b := range data {
			for n := 0; n < 8; n++ {
				bit := b>>n&1 != 0
				send(bit, &f)
				if !bit {
					ones = 0
				} else if ones++; ones == 6 {
					send(false, &f) // bit stuffing
					ones = 0
				}
			}
		}
		fields = append(fields, f)
	}
	return append(fields, field{Name: "end", bits: []line{{}, {}, idle}})
}

// crc16 calculates the checksum of a USB data packet.
func crc16(data []byte) uint16 {
	crc := uint16(0xffff)
	for _, b := range data {
		crc ^= uint16(b)
		for i := 0; i < 8; i++ {
			if crc&1 != 0 {
				crc = crc>>1 ^ 0xa001
			} else {
				crc >>= 1
			}
		}
	}
	return ^crc
}

// letterH returns the packet that package keyboard sends to type the letter H:
// a report with the right shift key (0x20) and the H key (0x0b).
func letterH() []field {
	report := []byte{0x20, 0x0b}
	crc := crc16(report)
	return encode(
		[]string{"sync", "data packet", "shift", "H", "checksum"},
		[][]byte{{0x80}, {0xc3}, report[:1], report[1:], {byte(crc), byte(crc >> 8)}})
}

type signal struct {
	SVG          template.HTML
	Bits         int
	Microseconds string
}

// drawSignal draws the packet for the letter H.
func drawSignal() signal {
	const (
		bitWidth = 20
		height   = 26 // of each of the lines
		margin   = 44 // on the left, for the names of the lines
		padding  = 3  // idle bits before and after the packet
		top      = 34 // for the names of the fields
		gap      = 18 // between the lines
	)
	fields := letterH()
	idle := line{dMinus: true}
	bits := []line{idle, idle, idle}
	var labels strings.Builder
	x := margin + padding*bitWidth
	count := 0
	for _, f := range fields {
		class := "field"
		if f.Name == "H" || f.Name == "shift" {
			class = "field key"
		}
		width := len(f.bits) * bitWidth
		fmt.Fprintf(&labels, `<g class="%s"><rect x="%d" y="0" width="%d" height="%d"/><text x="%d" y="17">%s</text></g>`,
			class, x+1, width-2, top+2*height+gap+12, x+8, f.Name)
		x += width
		bits = append(bits, f.bits...)
		count += len(f.bits)
	}
	bits = append(bits, idle, idle, idle)

	path := func(y int, level func(line) bool) string {
		var p strings.Builder
		for i, b := range bits {
			lineY := y + height
			if level(b) {
				lineY = y
			}
			command := "V"
			if i == 0 {
				command = fmt.Sprintf("M%d ", margin)
			}
			fmt.Fprintf(&p, "%s%dH%d", command, lineY, margin+(i+1)*bitWidth)
		}
		return p.String()
	}
	width := margin + len(bits)*bitWidth
	var svg strings.Builder
	fmt.Fprintf(&svg, `<svg viewBox="0 0 %d %d" width="%d" role="img" aria-label="The voltage on the two USB data lines while the packet for the letter H is sent">`,
		width, top+2*height+gap+12, width)
	svg.WriteString(labels.String())
	fmt.Fprintf(&svg, `<text class="line" x="0" y="%d">D−</text><path pathLength="1" d="%s"/>`,
		top+height/2+5, path(top, func(l line) bool { return l.dMinus }))
	fmt.Fprintf(&svg, `<text class="line" x="0" y="%d">D+</text><path pathLength="1" d="%s"/>`,
		top+height+gap+height/2+5, path(top+height+gap, func(l line) bool { return l.dPlus }))
	svg.WriteString("</svg>")
	return signal{
		SVG:          template.HTML(svg.String()),
		Bits:         count,
		Microseconds: fmt.Sprintf("%.0f", float64(count)*1e6/bitRate),
	}
}
