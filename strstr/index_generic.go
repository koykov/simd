//go:build !amd64 || appengine || !gc || purego

package strstr

func index(s, sep []byte) int {
	return indexGeneric(s, sep)
}
