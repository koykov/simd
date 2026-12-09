package indextoken

import "bytes"

func Index(b []byte) (i int) {
	return indexcall(b, indextoken)
}

func indexcall(b []byte, fn func([]byte) int) (i int) {
	n := len(b)
	if n < 128 {
		return indextokenGeneric(b)
	}
	n64 := n - n%64
	if i = fn(b[:n64]); i >= 0 {
		return i
	}
	if i = indextokenGeneric(b[n64:]); i >= 0 {
		return n64 + i
	}
	return -1
}

func IndexAt(b []byte, at int) (i int) {
	if at < 0 || at >= len(b) {
		return -1
	}
	if i = Index(b[at:]); i < 0 {
		return
	}
	return i + at
}

func indextokenGeneric(b []byte) (i int) {
	return bytes.IndexAny(b, ".[]@")
}

var _ = IndexAt
