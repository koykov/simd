//go:build !amd64 || appengine || !gc || purego

package base64

func encode(dst, src []byte, a *table) int {
	return libstdenc(dst, src, a)
}

func decode(dst, src []byte, a *table) (int, error) {
	return libstddec(dst, src, a)
}
