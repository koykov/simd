package reverse

// Bytes reverses b in place.
func Bytes(b []byte) {
	if len(b) < 128 {
		reverseGeneric(b)
		return
	}
	reverse(b)
}

func reverseGeneric(b []byte) {
	for i, j := 0, len(b)-1; i < j; i, j = i+1, j-1 {
		b[i], b[j] = b[j], b[i]
	}
}
