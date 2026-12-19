package base64

// EncodedLen returns the length in bytes of the padded base64 encoding of an
// input buffer of length n.
func EncodedLen(n int) int {
	return (n + 2) / 3 * 4
}

// EncodedLenRaw returns the length in bytes of the unpadded base64 encoding of
// an input buffer of length n.
func EncodedLenRaw(n int) int {
	return n/3*4 + (n%3*8+5)/6
}

// DecodedLen returns the maximum length in bytes of the decoded data
// corresponding to n bytes of padded base64-encoded data.
func DecodedLen(n int) int {
	return n / 4 * 3
}

// DecodedLenRaw returns the maximum length in bytes of the decoded data
// corresponding to n bytes of unpadded base64-encoded data.
func DecodedLenRaw(n int) int {
	return n/4*3 + n%4*6/8
}

// Encode encodes src using the standard base64 alphabet and writes
// EncodedLen(len(src)) bytes to dst. It returns the number of bytes written.
// Encode panics if dst is too small.
func Encode(dst, src []byte) int {
	if len(dst) < EncodedLen(len(src)) {
		panic("base64: output buffer too small")
	}
	return encode(dst, src, stdTable)
}

// AppendEncode appends the standard base64 encoding of src to dst and returns
// the extended buffer.
func AppendEncode(dst, src []byte) []byte {
	n := EncodedLen(len(src))
	off := len(dst)
	dst = grow(dst, n)
	encode(dst[off:], src, stdTable)
	return dst
}

// EncodeURL is like Encode but uses the URL-safe alphabet.
func EncodeURL(dst, src []byte) int {
	if len(dst) < EncodedLen(len(src)) {
		panic("base64: output buffer too small")
	}
	return encode(dst, src, urlTable)
}

// AppendEncodeURL is like AppendEncode but uses the URL-safe alphabet.
func AppendEncodeURL(dst, src []byte) []byte {
	n := EncodedLen(len(src))
	off := len(dst)
	dst = grow(dst, n)
	encode(dst[off:], src, urlTable)
	return dst
}

// EncodeRaw is like Encode but produces unpadded output.
func EncodeRaw(dst, src []byte) int {
	if len(dst) < EncodedLenRaw(len(src)) {
		panic("base64: output buffer too small")
	}
	return encode(dst, src, rawStdTable)
}

// AppendEncodeRaw is like AppendEncode but produces unpadded output.
func AppendEncodeRaw(dst, src []byte) []byte {
	n := EncodedLenRaw(len(src))
	off := len(dst)
	dst = grow(dst, n)
	encode(dst[off:], src, rawStdTable)
	return dst
}

// EncodeRawURL is like EncodeRaw but uses the URL-safe alphabet.
func EncodeRawURL(dst, src []byte) int {
	if len(dst) < EncodedLenRaw(len(src)) {
		panic("base64: output buffer too small")
	}
	return encode(dst, src, rawURLTable)
}

// AppendEncodeRawURL is like AppendEncodeRaw but uses the URL-safe alphabet.
func AppendEncodeRawURL(dst, src []byte) []byte {
	n := EncodedLenRaw(len(src))
	off := len(dst)
	dst = grow(dst, n)
	encode(dst[off:], src, rawURLTable)
	return dst
}

// Decode decodes src using the standard base64 alphabet and writes at most
// DecodedLen(len(src)) bytes to dst. It returns the number of bytes written.
// Decode panics if dst is too small.
func Decode(dst, src []byte) (int, error) {
	if len(dst) < DecodedLen(len(src)) {
		panic("base64: output buffer too small")
	}
	return decode(dst, src, stdTable)
}

// AppendDecode appends the standard base64 decoding of src to dst and returns
// the extended buffer. If src is malformed, AppendDecode returns dst unchanged.
func AppendDecode(dst, src []byte) []byte {
	n := decodedLenNoPad(src)
	off := len(dst)
	dst = grow(dst, n)
	w, err := decode(dst[off:], src, stdTable)
	if err != nil {
		return dst[:off]
	}
	return dst[:off+w]
}

// DecodeURL is like Decode but uses the URL-safe alphabet.
func DecodeURL(dst, src []byte) (int, error) {
	if len(dst) < DecodedLen(len(src)) {
		panic("base64: output buffer too small")
	}
	return decode(dst, src, urlTable)
}

// AppendDecodeURL is like AppendDecode but uses the URL-safe alphabet.
func AppendDecodeURL(dst, src []byte) []byte {
	n := decodedLenNoPad(src)
	off := len(dst)
	dst = grow(dst, n)
	w, err := decode(dst[off:], src, urlTable)
	if err != nil {
		return dst[:off]
	}
	return dst[:off+w]
}

// DecodeRaw is like Decode but accepts unpadded input.
func DecodeRaw(dst, src []byte) (int, error) {
	if len(dst) < DecodedLenRaw(len(src)) {
		panic("base64: output buffer too small")
	}
	return decode(dst, src, rawStdTable)
}

// AppendDecodeRaw is like AppendDecode but accepts unpadded input.
func AppendDecodeRaw(dst, src []byte) []byte {
	n := decodedLenNoPad(src)
	off := len(dst)
	dst = grow(dst, n)
	w, err := decode(dst[off:], src, rawStdTable)
	if err != nil {
		return dst[:off]
	}
	return dst[:off+w]
}

// DecodeRawURL is like DecodeRaw but uses the URL-safe alphabet.
func DecodeRawURL(dst, src []byte) (int, error) {
	if len(dst) < DecodedLenRaw(len(src)) {
		panic("base64: output buffer too small")
	}
	return decode(dst, src, rawURLTable)
}

// AppendDecodeRawURL is like AppendDecodeRaw but uses the URL-safe alphabet.
func AppendDecodeRawURL(dst, src []byte) []byte {
	n := decodedLenNoPad(src)
	off := len(dst)
	dst = grow(dst, n)
	w, err := decode(dst[off:], src, rawURLTable)
	if err != nil {
		return dst[:off]
	}
	return dst[:off+w]
}

func libstdenc(dst, src []byte, a *table) int {
	a.std.Encode(dst, src)
	return a.std.EncodedLen(len(src))
}

func libstddec(dst, src []byte, a *table) (int, error) {
	return a.std.Decode(dst, src)
}

func decodedLenNoPad(src []byte) int {
	n := len(src)
	for n > 0 && src[n-1] == '=' {
		n--
	}
	return n/4*3 + n%4*6/8
}

func grow(b []byte, n int) []byte {
	off := len(b)
	if cap(b)-off >= n {
		b = b[:off+n]
	} else {
		b = append(b, make([]byte, n)...)
	}
	return b
}
