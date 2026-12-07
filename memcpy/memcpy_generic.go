//go:build !amd64 || appengine || !gc || purego

package memcpy

func memcpy64(dst, src []uint64) {
	memcpy64Generic(dst, src)
}
