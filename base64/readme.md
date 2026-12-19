# Base64

Vectorised base64 encoding and decoding (RFC 4648).

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/base64"

data := []byte("Lorem ipsum dolor sit amet...") // very big slice
dst := make([]byte, base64.EncodedLen(len(data)))
n := base64.Encode(dst, data)
println(string(dst[:n])) // encoded data, standard alphabet, padded

dec := make([]byte, base64.DecodedLen(n))
m, err := base64.Decode(dec, dst[:n])
println(err) // nil
println(string(dec[:m])) // Lorem ipsum dolor sit amet...
```

The solution is optimized for very long input data.

## Alphabets and padding

Package supports the standard and URL-safe alphabets, with and without padding:
* standard alphabet, padded - [`Encode`](base64.go)/[`Decode`](base64.go);
* URL-safe alphabet, padded - [`EncodeURL`](base64.go)/[`DecodeURL`](base64.go);
* standard alphabet, no padding - [`EncodeRaw`](base64.go)/[`DecodeRaw`](base64.go);
* URL-safe alphabet, no padding - [`EncodeRawURL`](base64.go)/[`DecodeRawURL`](base64.go).

Length helpers: [`EncodedLen`](base64.go), [`EncodedLenRaw`](base64.go), [`DecodedLen`](base64.go),
[`DecodedLenRaw`](base64.go). `Append*` variants append to the given buffer.

[`Encode`](base64.go) and [`Decode`](base64.go) panic if `dst` is too small. Decoding follows `encoding/base64`
behavior, including ignoring newline characters and reporting malformed input as
`encoding/base64.CorruptInputError`.

## Implementation

On amd64 complete blocks are processed with SIMD code (SSSE3, AVX2, AVX512BW); the rest is delegated to
`encoding/base64`. Other architectures use `encoding/base64` directly.
