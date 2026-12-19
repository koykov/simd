package base32

import (
	"bytes"
	std "encoding/base32"
	"strconv"
	"testing"
)

type stage struct {
	src    []byte
	enc    []byte
	encHex []byte
}

var stages []stage

func init() {
	for i := 1; i < 1e9; i *= 10 {
		src := make([]byte, i)
		for j := range src {
			src[j] = byte(j)
		}
		stages = append(stages, stage{
			src:    src,
			enc:    []byte(std.StdEncoding.EncodeToString(src)),
			encHex: []byte(std.HexEncoding.EncodeToString(src)),
		})
	}
}

func testfnEnc(t *testing.T, fn func(dst, src []byte) int, hex bool) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.src)), func(t *testing.T) {
			want := st.enc
			if hex {
				want = st.encHex
			}
			dst := make([]byte, EncodedLen(len(st.src)))
			n := fn(dst, st.src)
			if n != len(want) || !bytes.Equal(dst[:n], want) {
				t.Errorf("mismatch found: n=%d, want %d", n, len(want))
			}
		})
	}
}

func testfnDec(t *testing.T, fn func(dst, src []byte) (int, error), hex bool) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.src)), func(t *testing.T) {
			in := st.enc
			if hex {
				in = st.encHex
			}
			dst := make([]byte, DecodedLen(len(in)))
			n, err := fn(dst, in)
			if err != nil {
				t.Errorf("decode error: %v", err)
				return
			}
			if n != len(st.src) || !bytes.Equal(dst[:n], st.src) {
				t.Errorf("mismatch found: n=%d, want %d", n, len(st.src))
			}
		})
	}
}

func benchfnEnc(b *testing.B, fn func(dst, src []byte) int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		b.Run(strconv.Itoa(len(st.src)), func(b *testing.B) {
			dst := make([]byte, EncodedLen(len(st.src)))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.src)))
			for j := 0; j < b.N; j++ {
				fn(dst, st.src)
			}
		})
	}
}

func benchfnDec(b *testing.B, fn func(dst, src []byte) (int, error), hex bool) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		in := st.enc
		if hex {
			in = st.encHex
		}
		b.Run(strconv.Itoa(len(st.src)), func(b *testing.B) {
			dst := make([]byte, DecodedLen(len(in)))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.src)))
			for j := 0; j < b.N; j++ {
				if _, err := fn(dst, in); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
