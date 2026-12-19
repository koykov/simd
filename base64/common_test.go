package base64

import (
	"bytes"
	std "encoding/base64"
	"strconv"
	"testing"
)

const (
	variantStd = iota
	variantURL
	variantRaw
	variantRawURL
)

type stage struct {
	src       []byte
	enc       []byte
	encURL    []byte
	encRaw    []byte
	encRawURL []byte
}

var stages []stage

func init() {
	for i := 1; i < 1e9; i *= 10 {
		src := make([]byte, i)
		for j := range src {
			src[j] = byte(j)
		}
		stages = append(stages, stage{
			src:       src,
			enc:       []byte(std.StdEncoding.EncodeToString(src)),
			encURL:    []byte(std.URLEncoding.EncodeToString(src)),
			encRaw:    []byte(std.RawStdEncoding.EncodeToString(src)),
			encRawURL: []byte(std.RawURLEncoding.EncodeToString(src)),
		})
	}
}

func stageEnc(st *stage, v int) []byte {
	switch v {
	case variantURL:
		return st.encURL
	case variantRaw:
		return st.encRaw
	case variantRawURL:
		return st.encRawURL
	default:
		return st.enc
	}
}

func stageDecLen(v, n int) int {
	if v == variantRaw || v == variantRawURL {
		return DecodedLenRaw(n)
	}
	return DecodedLen(n)
}

func testfnEnc(t *testing.T, fn func(dst, src []byte) int, v int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.src)), func(t *testing.T) {
			want := stageEnc(st, v)
			dst := make([]byte, len(want))
			n := fn(dst, st.src)
			if n != len(want) || !bytes.Equal(dst[:n], want) {
				t.Errorf("mismatch found: n=%d, want %d", n, len(want))
			}
		})
	}
}

func testfnDec(t *testing.T, fn func(dst, src []byte) (int, error), v int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.src)), func(t *testing.T) {
			in := stageEnc(st, v)
			dst := make([]byte, stageDecLen(v, len(in)))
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

func benchfnDec(b *testing.B, fn func(dst, src []byte) (int, error), v int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		in := stageEnc(st, v)
		b.Run(strconv.Itoa(len(st.src)), func(b *testing.B) {
			dst := make([]byte, stageDecLen(v, len(in)))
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
