package base32

import (
	std "encoding/base32"
	"encoding/binary"
)

const (
	alphabetDefault = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	alphabetHex     = "0123456789ABCDEFGHIJKLMNOPQRSTUV"
)

// table holds the encoding/base32 codec and the SIMD constants.
type table struct {
	std *std.Encoding
	enc [8][16]byte
	dec [10][16]byte
}

func newTable(enc *std.Encoding, hex bool) *table {
	a := &table{std: enc}

	// Encode constants.
	a.putBytes(&a.enc[0], 1, 0, 2, 1, 3, 2, 4, 3, 6, 5, 7, 6, 8, 7, 9, 8)
	a.putWords(&a.enc[1],
		0x1f<<11, 0x1f<<9, 0x1f<<7, 0x1f<<5,
		0x1f<<11, 0x1f<<9, 0x1f<<7, 0x1f<<5)
	a.putWords(&a.enc[2],
		1<<5, 1<<7, 1<<9, 1<<11,
		1<<5, 1<<7, 1<<9, 1<<11)
	a.putWords(&a.enc[3],
		0x1f<<6, 0x1f<<4, 0x1f<<2, 0x1f<<0,
		0x1f<<6, 0x1f<<4, 0x1f<<2, 0x1f<<0)
	a.putWords(&a.enc[4],
		1<<2, 1<<4, 1<<6, 1<<8,
		1<<2, 1<<4, 1<<6, 1<<8)

	threshold := byte(26)
	shiftA := byte('A')
	shiftB := byte('2' - 26)
	if hex {
		threshold = 10
		shiftA = '0'
		shiftB = 'A' - 10
	}
	a.fill(&a.enc[5], threshold)
	a.fill(&a.enc[6], shiftA)
	a.fill(&a.enc[7], shiftB)

	// Decode constants.
	a.putWords(&a.dec[0],
		0x0120, 0x0120, 0x0120, 0x0120,
		0x0120, 0x0120, 0x0120, 0x0120)
	a.putWords(&a.dec[1],
		1<<14, 1<<4, 1<<10, 1,
		1<<14, 1<<4, 1<<10, 1)
	a.putBytes(&a.dec[2], 0x0f, 0, 0, 0, 0, 0, 0, 0, 0x0f, 0, 0, 0, 0, 0, 0, 0)
	a.putBytes(&a.dec[3],
		2, 1, 0, 5, 4,
		10, 9, 8, 13, 12,
		0xff, 0xff, 0xff, 0xff, 0xff, 0xff)

	var lo1, n1, sh1, lo2, n2, sh2 byte
	if !hex {
		lo1, n1, sh1 = 'A', 26, 'A'
		lo2, n2, sh2 = '2', 6, '2'-26
	} else {
		lo1, n1, sh1 = '0', 10, '0'
		lo2, n2, sh2 = 'A', 22, 'A'-10
	}
	a.fill(&a.dec[4], 128+lo1)
	a.fill(&a.dec[5], 128+n1) // int8(-128+n1)
	a.fill(&a.dec[6], sh1)
	a.fill(&a.dec[7], 128+lo2)
	a.fill(&a.dec[8], 128+n2) // int8(-128+n2)
	a.fill(&a.dec[9], sh2)

	return a
}

func (t *table) fill(p *[16]byte, v byte) {
	for i := range p {
		p[i] = v
	}
}

func (t *table) putBytes(p *[16]byte, b ...byte) {
	copy(p[:], b)
}

func (t *table) putWords(p *[16]byte, w ...uint16) {
	for i, v := range w {
		binary.LittleEndian.PutUint16(p[i*2:], v)
	}
}

var (
	stdTable = newTable(std.StdEncoding, false)
	hexTable = newTable(std.HexEncoding, true)
)
