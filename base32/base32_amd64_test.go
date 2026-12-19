//go:build amd64 && gc && !purego && !appengine

package base32

import (
	"bytes"
	std "encoding/base32"
	"testing"

	"golang.org/x/sys/cpu"
)

func encCall(fn func(dst, src []byte, tbl *byte) int, a *table) func(dst, src []byte) int {
	return func(dst, src []byte) int { return callencfn(fn, dst, src, a) }
}

func decCall(fn func(dst, src []byte, tbl *byte) int, a *table) func(dst, src []byte) (int, error) {
	return func(dst, src []byte) (int, error) { return calldecfn(fn, dst, src, a) }
}

func TestEncode(t *testing.T) {
	a := stdTable
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), false) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), false) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), false) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), false) })
	}
}

func TestEncodeHex(t *testing.T) {
	a := hexTable
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), true) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), true) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), true) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), true) })
	}
}

func TestDecode(t *testing.T) {
	a := stdTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), false) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), false) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), false) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), false) })
	}
}

func TestDecodeHex(t *testing.T) {
	a := hexTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), true) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), true) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), true) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), true) })
	}
}

// TestDecodeAllChars checks that every byte value is accepted only if it belongs to the alphabet.
func TestDecodeAllChars(t *testing.T) {
	check := func(t *testing.T, fn func(dst, src []byte, tbl *byte) int, a *table, enc *std.Encoding) {
		for b := 0; b < 256; b++ {
			in := bytes.Repeat([]byte{byte(b)}, 64)
			want, werr := enc.DecodeString(string(in))
			dst := make([]byte, DecodedLen(len(in)))
			n, err := calldecfn(fn, dst, in, a)
			if (werr == nil) != (err == nil) {
				t.Fatalf("char %#x: err=%v, stdlib err=%v", b, err, werr)
			}
			if err == nil && (n != len(want) || !bytes.Equal(dst[:n], want)) {
				t.Fatalf("char %#x: got %q, want %q", b, dst[:n], want)
			}
		}
	}
	t.Run("generic", func(t *testing.T) {
		check(t, nil, stdTable, std.StdEncoding)
		check(t, nil, hexTable, std.HexEncoding)
	})
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) {
			check(t, decodeSSE, stdTable, std.StdEncoding)
			check(t, decodeSSE, hexTable, std.HexEncoding)
		})
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) {
			check(t, decodeAVX2, stdTable, std.StdEncoding)
			check(t, decodeAVX2, hexTable, std.HexEncoding)
		})
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) {
			check(t, decodeAVX512, stdTable, std.StdEncoding)
			check(t, decodeAVX512, hexTable, std.HexEncoding)
		})
	}
}

func BenchmarkEncode(b *testing.B) {
	a := stdTable
	b.Run("generic", func(b *testing.B) { benchfnEnc(b, encCall(nil, a)) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnEnc(b, encCall(encodeSSE, a)) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnEnc(b, encCall(encodeAVX2, a)) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnEnc(b, encCall(encodeAVX512, a)) })
	}
}

func BenchmarkEncodeHex(b *testing.B) {
	a := hexTable
	b.Run("generic", func(b *testing.B) { benchfnEnc(b, encCall(nil, a)) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnEnc(b, encCall(encodeSSE, a)) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnEnc(b, encCall(encodeAVX2, a)) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnEnc(b, encCall(encodeAVX512, a)) })
	}
}

func BenchmarkDecode(b *testing.B) {
	a := stdTable
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), false) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), false) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), false) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), false) })
	}
}

func BenchmarkDecodeHex(b *testing.B) {
	a := hexTable
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), true) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), true) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), true) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), true) })
	}
}
