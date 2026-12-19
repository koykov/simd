# Base32

Vectorised base32 encoding and decoding (RFC 4648).

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/base32"

data := []byte("Lorem ipsum dolor sit amet...") // very big slice
dst := make([]byte, base32.EncodedLen(len(data)))
n := base32.Encode(dst, data)
println(string(dst[:n])) // encoded data, standard alphabet, padded

dec := make([]byte, base32.DecodedLen(n))
m, err := base32.Decode(dec, dst[:n])
println(err) // nil
println(string(dec[:m])) // Lorem ipsum dolor sit amet...
```

The solution is optimized for very long input data.

## Alphabets

Package supports two RFC 4648 alphabets:
* standard alphabet (`A-Z2-7`) - [`Encode`](base32.go)/[`Decode`](base32.go);
* extended hex alphabet (`0-9A-V`) - [`EncodeHex`](base32.go)/[`DecodeHex`](base32.go).

## Input data

[`Decode`](base32.go) and [`DecodeHex`](base32.go) require correctly padded input with length divisible by 8, the same
as `encoding/base32`. [`Encode`](base32.go) and [`Decode`](base32.go) panic if `dst` is too small.

## Implementation

On amd64 complete blocks are processed with SIMD code (SSSE3, AVX2, AVX512BW); the rest is delegated to
`encoding/base32`. Other architectures use `encoding/base32` directly.
