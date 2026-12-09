package memcpy

// Copy64 copies contents of src to dst.
// !CAUTION: overlap isn't supported.
func Copy64(dst, src []uint64) {
	mx := mini(len(dst), len(src))
	memcpy64(dst[:mx], src[:mx])
}

func memcpy64Generic(dst, src []uint64) {
	copy(dst, src)
}

func mini(a, b int) int {
	if a < b {
		return a
	}
	return b
}
