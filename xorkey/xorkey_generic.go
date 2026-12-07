//go:build !amd64 || appengine || !gc || purego

package xorkey

func encode32(data, key []byte) {
	encodeGeneric(data, key)
}

func encode64(data, key []byte) {
	encodeGeneric(data, key)
}
