package base32

// EncodedLen returns the length in bytes of the base32 encoding of an input
// buffer of length n.
func EncodedLen(n int) int {
	return (n + 4) / 5 * 8
}

// DecodedLen returns the maximum length in bytes of the decoded data
// corresponding to n bytes of base32-encoded data.
func DecodedLen(n int) int {
	return n / 8 * 5
}

// Encode encodes src using the standard alphabet and writes EncodedLen(len(src))
// bytes to dst. It returns the number of bytes written.
// Encode panics if dst is too small.
func Encode(dst, src []byte) int {
	if len(dst) < EncodedLen(len(src)) {
		panic("base32: output buffer too small")
	}
	return encode(dst, src, stdTable)
}

// EncodeHex is like Encode but uses the extended hex alphabet.
func EncodeHex(dst, src []byte) int {
	if len(dst) < EncodedLen(len(src)) {
		panic("base32: output buffer too small")
	}
	return encode(dst, src, hexTable)
}

// Decode decodes src using the standard alphabet and writes at most
// DecodedLen(len(src)) bytes to dst. It returns the number of bytes written.
// The input must be correctly padded and have length divisible by 8.
// Decode panics if dst is too small.
func Decode(dst, src []byte) (int, error) {
	if len(dst) < DecodedLen(len(src)) {
		panic("base32: output buffer too small")
	}
	return decode(dst, src, stdTable)
}

// DecodeHex is like Decode but uses the extended hex alphabet.
func DecodeHex(dst, src []byte) (int, error) {
	if len(dst) < DecodedLen(len(src)) {
		panic("base32: output buffer too small")
	}
	return decode(dst, src, hexTable)
}

func libstdenc(dst, src []byte, a *table) int {
	a.std.Encode(dst, src)
	return EncodedLen(len(src))
}

func libstddec(dst, src []byte, a *table) (int, error) {
	return a.std.Decode(dst, src)
}
