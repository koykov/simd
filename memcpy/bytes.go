package memcpy

import "unsafe"

// Copy copies src to dst.
// !CAUTION: overlap isn't supported.
func Copy(dst, src []byte) {
	memcpycall(dst, src, memcpy64)
}

func memcpycall(dst, src []byte, fn func([]uint64, []uint64)) {
	mx := mini(len(dst), len(src))
	dst, src = dst[:mx], src[:mx]
	const blocksz = 32
	n := len(src)
	if n == 0 {
		return
	}
	if n >= blocksz {
		n64 := (n - n%blocksz) / 8
		type sh struct {
			p    uintptr
			l, c int
		}
		hsrc := sh{p: uintptr(unsafe.Pointer(&src[0])), l: n64, c: n64}
		psrc64 := *(*[]uint64)(unsafe.Pointer(&hsrc))
		hdst := sh{p: uintptr(unsafe.Pointer(&dst[0])), l: n64, c: n64}
		pdst64 := *(*[]uint64)(unsafe.Pointer(&hdst))
		fn(pdst64, psrc64)
		src = src[n64*8:]
		dst = dst[n64*8:]
		n = len(src)
	}
	copy(dst, src)
}
