//go:build amd64 && gc && !purego && !appengine

package base64

import (
	"bytes"
	std "encoding/base64"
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
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), variantStd) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), variantStd) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), variantStd) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), variantStd) })
	}
}

func TestEncodeURL(t *testing.T) {
	a := urlTable
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), variantURL) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), variantURL) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), variantURL) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), variantURL) })
	}
}

func TestEncodeRaw(t *testing.T) {
	a := rawStdTable
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), variantRaw) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), variantRaw) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), variantRaw) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), variantRaw) })
	}
}

func TestEncodeRawURL(t *testing.T) {
	a := rawURLTable
	t.Run("generic", func(t *testing.T) { testfnEnc(t, encCall(nil, a), variantRawURL) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnEnc(t, encCall(encodeSSE, a), variantRawURL) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX2, a), variantRawURL) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnEnc(t, encCall(encodeAVX512, a), variantRawURL) })
	}
}

func TestDecode(t *testing.T) {
	a := stdTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), variantStd) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), variantStd) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), variantStd) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), variantStd) })
	}
}

func TestDecodeURL(t *testing.T) {
	a := urlTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), variantURL) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), variantURL) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), variantURL) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), variantURL) })
	}
}

func TestDecodeRaw(t *testing.T) {
	a := rawStdTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), variantRaw) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), variantRaw) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), variantRaw) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), variantRaw) })
	}
}

func TestDecodeRawURL(t *testing.T) {
	a := rawURLTable
	t.Run("generic", func(t *testing.T) { testfnDec(t, decCall(nil, a), variantRawURL) })
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) { testfnDec(t, decCall(decodeSSE, a), variantRawURL) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testfnDec(t, decCall(decodeAVX2, a), variantRawURL) })
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) { testfnDec(t, decCall(decodeAVX512, a), variantRawURL) })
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
		check(t, nil, urlTable, std.URLEncoding)
		check(t, nil, rawStdTable, std.RawStdEncoding)
		check(t, nil, rawURLTable, std.RawURLEncoding)
	})
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) {
			check(t, decodeSSE, stdTable, std.StdEncoding)
			check(t, decodeSSE, urlTable, std.URLEncoding)
			check(t, decodeSSE, rawStdTable, std.RawStdEncoding)
			check(t, decodeSSE, rawURLTable, std.RawURLEncoding)
		})
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) {
			check(t, decodeAVX2, stdTable, std.StdEncoding)
			check(t, decodeAVX2, urlTable, std.URLEncoding)
			check(t, decodeAVX2, rawStdTable, std.RawStdEncoding)
			check(t, decodeAVX2, rawURLTable, std.RawURLEncoding)
		})
	}
	if cpu.X86.HasAVX512BW {
		t.Run("avx512", func(t *testing.T) {
			check(t, decodeAVX512, stdTable, std.StdEncoding)
			check(t, decodeAVX512, urlTable, std.URLEncoding)
			check(t, decodeAVX512, rawStdTable, std.RawStdEncoding)
			check(t, decodeAVX512, rawURLTable, std.RawURLEncoding)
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

func BenchmarkEncodeURL(b *testing.B) {
	a := urlTable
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

func BenchmarkEncodeRaw(b *testing.B) {
	a := rawStdTable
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

func BenchmarkEncodeRawURL(b *testing.B) {
	a := rawURLTable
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
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), variantStd) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), variantStd) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), variantStd) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), variantStd) })
	}
}

func BenchmarkDecodeURL(b *testing.B) {
	a := urlTable
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), variantURL) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), variantURL) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), variantURL) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), variantURL) })
	}
}

func BenchmarkDecodeRaw(b *testing.B) {
	a := rawStdTable
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), variantRaw) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), variantRaw) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), variantRaw) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), variantRaw) })
	}
}

func BenchmarkDecodeRawURL(b *testing.B) {
	a := rawURLTable
	b.Run("generic", func(b *testing.B) { benchfnDec(b, decCall(nil, a), variantRawURL) })
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfnDec(b, decCall(decodeSSE, a), variantRawURL) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX2, a), variantRawURL) })
	}
	if cpu.X86.HasAVX512BW {
		b.Run("avx512", func(b *testing.B) { benchfnDec(b, decCall(decodeAVX512, a), variantRawURL) })
	}
}
