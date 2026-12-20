# Countbyte

Vectorised count occurrences of given byte in bytes slice.

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/countbyte"

data := []byte("Lorem ipsum dolor sit amet...") // very big slice
n := countbyte.Count(data, 'e')
println(n) // 2
```

The solution is optimized for very long input data.

## Implementation

On amd64 complete 64-byte blocks are processed with SIMD code (SSE2, AVX2, AVX512BW); the rest is delegated to
`bytes.Count`. Other architectures use `bytes.Count` directly.
