//go:build amd64 && gc && !purego && !appengine

package base32

import (
	libstd "encoding/base32"

	"golang.org/x/sys/cpu"
)

var (
	encodeAMD64 func(dst, src []byte, tbl *byte) int
	decodeAMD64 func(dst, src []byte, tbl *byte) int
)

func init() {
	if cpu.X86.HasAVX512BW {
		encodeAMD64 = encodeAVX512
		decodeAMD64 = decodeAVX512
		return
	}
	if cpu.X86.HasAVX2 {
		encodeAMD64 = encodeAVX2
		decodeAMD64 = decodeAVX2
		return
	}
	if cpu.X86.HasSSSE3 {
		encodeAMD64 = encodeSSE
		decodeAMD64 = decodeSSE
	}
}

func encode(dst, src []byte, a *table) int {
	return callencfn(encodeAMD64, dst, src, a)
}

func decode(dst, src []byte, a *table) (int, error) {
	return calldecfn(decodeAMD64, dst, src, a)
}

// callencfn encodes full blocks with fn and the remainder with encoding/base32.
func callencfn(fn func(dst, src []byte, tbl *byte) int, dst, src []byte, a *table) int {
	if fn == nil || len(src) == 0 {
		return libstdenc(dst, src, a)
	}
	n := fn(dst, src, &a.enc[0][0])
	if n == 0 {
		return libstdenc(dst, src, a)
	}
	w := n * 8 / 5
	if n < len(src) {
		libstdenc(dst[w:], src[n:], a)
		w += EncodedLen(len(src) - n)
	}
	return w
}

// calldecfn decodes full blocks with fn and the remainder with encoding/base32.
func calldecfn(fn func(dst, src []byte, tbl *byte) int, dst, src []byte, a *table) (int, error) {
	if fn == nil || len(src)%8 != 0 {
		return libstddec(dst, src, a)
	}
	n := fn(dst, src, &a.dec[0][0])
	if n == 0 {
		return libstddec(dst, src, a)
	}
	w := n * 5 / 8
	if n == len(src) {
		return w, nil
	}
	wn, err := libstddec(dst[w:], src[n:], a)
	if err != nil {
		if e, ok := err.(libstd.CorruptInputError); ok {
			return 0, libstd.CorruptInputError(int64(e) + int64(n))
		}
		return 0, err
	}
	return w + wn, nil
}

//go:noescape
func encodeSSE(dst, src []byte, tbl *byte) int

//go:noescape
func decodeSSE(dst, src []byte, tbl *byte) int

//go:noescape
func encodeAVX2(dst, src []byte, tbl *byte) int

//go:noescape
func decodeAVX2(dst, src []byte, tbl *byte) int

//go:noescape
func encodeAVX512(dst, src []byte, tbl *byte) int

//go:noescape
func decodeAVX512(dst, src []byte, tbl *byte) int
