# Vector

Vectorised element-wise operations over float32 and float64 slices.

## Usage

The minimal working example:
```go
import "github.com/koykov/simd/vector"

a := []float32{1, 2, 3} // very big slice
b := []float32{4, 5, 6} // very big slice
println(vector.Dist(a, b)) // 27

dst := vector.Mul(nil, a, b)
println(dst) // [4 10 18]

common := []float32{1, 2, 3}
in := []float32{1, 2, 3, 4, 5, 6}
dst = vector.MulMany(dst, in, common)
println(dst) // [1 4 9 4 10 18]
```

The solution is optimized for very long input data.

## Operations

* `Dist`/`Dist64` — squared Euclidean distance; uses the shorter slice.
* `Mul`/`Mul64` — element-wise multiplication; uses the shorter slice.
* `DistMany`/`DistMany64` — squared distances from each row of flat `in` to `common`.
* `MulMany`/`MulMany64` — element-wise multiplication of each row of flat `in` by `common`.

`dst` is grown or reallocated as needed and returned. For `Many` variants, `common` defines the row length; a
trailing incomplete row is ignored. `dst` may alias `in` for in-place operations.

## Implementation

On amd64 vector blocks are processed with SIMD code (SSE2, AVX2, AVX512F); tails and other architectures use
scalar loops.
