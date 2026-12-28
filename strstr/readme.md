# Strstr

Vectorised substring search over bytes slices.

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/strstr"

data := []byte("Lorem ipsum dolor sit amet...") // very big slice
i := strstr.Index(data, []byte("ipsum"))
println(i) // 6

ok := strstr.Contains(data, []byte("ipsum"))
println(ok) // true
```

The solution is optimized for very long input data.

## Implementation

The amd64 implementation is a Go/Plan9 assembly port of the C++ [sse4-strstr](https://github.com/WojciechMula/sse4-strstr) library (Wojciech Muła).

Blocks of 16/32/64 bytes are filtered by the first, second and last needle bytes with SSE2, AVX2 or AVX512BW masks,
and only candidate positions are verified. The search supports needle lengths of any size without a cutoff.
Slices up to 64 KiB use a separate small-input path (masked loads for slices up to 64 bytes and an overlapping last
block for the rest); longer slices use the main block search with a scalar tail. Other architectures, as well as
`purego` builds, use `bytes.Index` directly.

### Differences from the original C++ `sse4-strstr`

- Only the generic SSE2, AVX2 and AVX512BW block-search variants are ported; the C++ SSE4.1 `MPSADBW`, SSE4.2
  `PCMPESTRM`, AVX512F, SWAR, scalar and ARM Neon/AArch64 implementations are not included.
- Memory accesses are bounded to the input slices: the C++ code may read past the end of the haystack/needle in its
  unrolled loops and fixed-width comparisons. The Go version uses safe block bounds, an overlapping last block for
  the small path and bounded candidate checks.
- A second-byte filter is added to the SIMD mask alongside the first/last bytes, which greatly reduces false
  candidates on patterns with common boundary bytes.
- Added a dedicated small-input path with masked AVX512 loads for short slices and overlapping blocks instead of a
  scalar tail.
- Candidate verification is implemented in assembly using size-specialized/chunked loads instead of C++ templates
  plus libc `memcmp`.

### Differences from Go `bytes.Index` assembly

- Go's `internal/bytealg` amd64 assembly switches between scalar/SSE2/AVX2 code for patterns up to 63 bytes (plus an
  SSE4.2 `PCMPESTRI` path) and relies on Go-level `IndexByte`, cutover and Rabin-Karp logic for longer patterns.
- This package is not a fork of that assembly: it uses block masks over the whole haystack for all pattern lengths,
  has a native AVX512BW path, checks the second byte and has no per-length `MaxLen` cutoff or cutover logic.
- The `generic` platform fallback is still `bytes.Index`.
