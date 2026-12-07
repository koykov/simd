//go:build !amd64 || appengine || !gc || purego

package memequal

func memequal64(a, b []uint64) bool {
	return memequal64Generic(a, b)
}
