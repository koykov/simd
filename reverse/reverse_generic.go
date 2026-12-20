//go:build !amd64 || appengine || !gc || purego

package reverse

func reverse(b []byte) {
	reverseGeneric(b)
}
