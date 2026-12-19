package base64

import (
	std "encoding/base64"
	"encoding/binary"
	"unsafe"
)

const (
	alphabetStd = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"
	alphabetURL = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
)

const (
	encBlocks     = 14
	decBlocks     = 15
	encAVX2Base   = 256
	encAVX512Base = 704
	encTableSize  = 1600
	decAVX2Base   = 256
	decAVX512Base = 768
	decTableSize  = 1728
)

// table holds the encoding/base64 codec and the SIMD constants.
type table struct {
	std *std.Encoding
	enc []byte
	dec []byte
}

var (
	stdTable    = newTable(std.StdEncoding, false)
	urlTable    = newTable(std.URLEncoding, true)
	rawStdTable = newTable(std.RawStdEncoding, false)
	rawURLTable = newTable(std.RawURLEncoding, true)
)

func fill(p *[16]byte, v byte) {
	for i := range p {
		p[i] = v
	}
}

func putBytes(p *[16]byte, b ...byte) {
	copy(p[:], b)
}

func putWords(p *[16]byte, w ...uint16) {
	for i, v := range w {
		binary.LittleEndian.PutUint16(p[i*2:], v)
	}
}

func putDword(p *[16]byte, v uint32) {
	for i := 0; i < 16; i += 4 {
		binary.LittleEndian.PutUint32(p[i:], v)
	}
}

// putBlock stores a 16-byte constant replicated to fill a stride-sized block.
func putBlock(dst []byte, base, stride, i int, b *[16]byte) {
	off := base + i*stride
	for j := 0; j < stride; j += 16 {
		copy(dst[off+j:], b[:])
	}
}

func fillEnc(dst []byte, blocks *[encBlocks][16]byte) {
	for i := range blocks {
		putBlock(dst, 0, 16, i, &blocks[i])
		putBlock(dst, encAVX2Base, 32, i, &blocks[i])
		putBlock(dst, encAVX512Base, 64, i, &blocks[i])
	}
}

func fillDec(dst []byte, blocks *[decBlocks][16]byte) {
	for i := range blocks {
		putBlock(dst, 0, 16, i, &blocks[i])
		putBlock(dst, decAVX2Base, 32, i, &blocks[i])
		putBlock(dst, decAVX512Base, 64, i, &blocks[i])
	}
}

// alignedBuf returns a slice of length n whose first byte is 64-byte aligned.
func alignedBuf(n int) []byte {
	b := make([]byte, n+64)
	off := (64 - int(uintptr(unsafe.Pointer(&b[0]))&63)) & 63
	return b[off : off+n]
}

func newTable(enc *std.Encoding, url bool) *table {
	t := &table{
		std: enc,
		enc: alignedBuf(encTableSize),
		dec: alignedBuf(decTableSize),
	}
	alpha := alphabetStd
	if url {
		alpha = alphabetURL
	}

	var eb [encBlocks][16]byte
	// Encode constants.
	putBytes(&eb[0], 1, 0, 2, 1, 4, 3, 5, 4, 7, 6, 8, 7, 10, 9, 11, 10)
	putDword(&eb[1], 0x0fc0fc00)
	putDword(&eb[2], 0x04000040)
	putDword(&eb[3], 0x003f03f0)
	putDword(&eb[4], 0x01000010)
	fill(&eb[5], 25)
	fill(&eb[6], 51)
	fill(&eb[7], 61)
	fill(&eb[8], 63)
	fill(&eb[9], 6)
	fill(&eb[10], 0xb5) // -75
	sh62 := int(alpha[62]) - 62
	sh63 := int(alpha[63]) - 63
	fill(&eb[11], byte(int8(sh62+4)))
	fill(&eb[12], byte(int8(sh63-sh62)))
	fill(&eb[13], 65)
	fillEnc(t.enc, &eb)

	var db [decBlocks][16]byte
	// Decode constants.
	fill(&db[0], byte(128+'A'))
	fill(&db[1], byte(128+26))
	fill(&db[2], 'A')
	fill(&db[3], byte(128+'a'))
	fill(&db[4], 'a'-26)
	fill(&db[5], byte(128+'0'))
	fill(&db[6], byte(128+10))
	fill(&db[7], 0xfc) // -4
	fill(&db[8], alpha[62])
	fill(&db[9], alpha[63])
	fill(&db[10], 62)
	fill(&db[11], 63)
	putWords(&db[12],
		0x0140, 0x0140, 0x0140, 0x0140,
		0x0140, 0x0140, 0x0140, 0x0140)
	putWords(&db[13],
		0x1000, 0x0001, 0x1000, 0x0001,
		0x1000, 0x0001, 0x1000, 0x0001)
	putBytes(&db[14], 2, 1, 0, 6, 5, 4, 10, 9, 8, 14, 13, 12, 0x80, 0x80, 0x80, 0x80)
	fillDec(t.dec, &db)

	return t
}
