package strstr

import (
	"bytes"

	"github.com/koykov/simd/indexbyte"
	"github.com/koykov/simd/memequal"
)

// Index returns the index of the first occurrence of sep in s, or -1 if sep is
// not present in s.
func Index(s, sep []byte) int {
	n := len(sep)
	switch {
	case n == 0:
		return 0
	case n == 1:
		return indexbyte.Index(s, sep[0])
	case n > len(s):
		return -1
	case n == len(s):
		if memequal.Equal(s, sep) {
			return 0
		}
		return -1
	}
	return index(s, sep)
}

// Contains reports whether subslice is within b.
func Contains(b, subslice []byte) bool {
	return Index(b, subslice) >= 0
}

func indexGeneric(s, sep []byte) int {
	return bytes.Index(s, sep)
}
