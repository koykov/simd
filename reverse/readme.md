# Reverse

Vectorised in-place bytes slice reversal.

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/reverse"

data := []byte("Lorem ipsum dolor sit amet...") // very big slice
reverse.Bytes(data)
println(string(data)) // ...tema tis rolod muspi meroL
```

The solution is optimized for very long input data.

## Implementation

On amd64 complete blocks are reversed in place with SIMD code (SSE2, SSSE3, AVX2, AVX512BW); the middle part is
processed with a scalar loop. Other architectures use the scalar loop directly.
