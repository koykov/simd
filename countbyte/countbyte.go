package countbyte

import "bytes"

// Count returns the number of occurrences of x in b.
func Count(b []byte, x byte) (n int) {
	return countcall(countbyte, b, x)
}

func countcall(fn func([]byte, byte) int, b []byte, x byte) (n int) {
	l := len(b)
	if l < 128 {
		return countbyteGeneric(b, x)
	}
	n64 := l - l%64
	n = fn(b[:n64], x)
	if n64 < l {
		n += countbyteGeneric(b[n64:], x)
	}
	return n
}

func countbyteGeneric(b []byte, x byte) (n int) {
	return bytes.Count(b, []byte{x})
}
