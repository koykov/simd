//go:build !amd64 || appengine || !gc || purego

package countbyte

func countbyte(b []byte, x byte) (n int) {
	return countbyteGeneric(b, x)
}
