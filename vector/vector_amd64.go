//go:build amd64 && gc && !purego && !appengine

package vector

import "golang.org/x/sys/cpu"

var (
	distFn       func(a, b []float32) float32
	dist64Fn     func(a, b []float64) float64
	mulManyFn    func(dst, in, common []float32, k int)
	mulMany64Fn  func(dst, in, common []float64, k int)
	distManyFn   func(dst, in, common []float32, k int)
	distMany64Fn func(dst, in, common []float64, k int)
)

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		distFn = distAVX512
		dist64Fn = dist64AVX512
		mulManyFn = mulManyAVX512
		mulMany64Fn = mulMany64AVX512
		distManyFn = distManyAVX512
		distMany64Fn = distMany64AVX512
		return
	}
	if cpu.X86.HasAVX2 {
		distFn = distAVX2
		dist64Fn = dist64AVX2
		mulManyFn = mulManyAVX2
		mulMany64Fn = mulMany64AVX2
		distManyFn = distManyAVX2
		distMany64Fn = distMany64AVX2
		return
	}
	if cpu.X86.HasSSE2 {
		distFn = distSSE2
		dist64Fn = dist64SSE2
		mulManyFn = mulManySSE2
		mulMany64Fn = mulMany64SSE2
		distManyFn = distManySSE2
		distMany64Fn = distMany64SSE2
	}
}

func dist(a, b []float32) float32 {
	n := len(a)
	nv := n &^ 15
	if distFn == nil || nv == 0 {
		return distGeneric(a, b)
	}
	s := distFn(a[:nv], b[:nv])
	if nv < n {
		s += distGeneric(a[nv:], b[nv:])
	}
	return s
}

func dist64(a, b []float64) float64 {
	n := len(a)
	nv := n &^ 7
	if dist64Fn == nil || nv == 0 {
		return dist64Generic(a, b)
	}
	s := dist64Fn(a[:nv], b[:nv])
	if nv < n {
		s += dist64Generic(a[nv:], b[nv:])
	}
	return s
}

func mulMany(dst, in, common []float32, k int) {
	n := len(common)
	nv := n &^ 15
	if mulManyFn == nil || nv == 0 {
		mulManyGeneric(dst, in, common, k)
		return
	}
	mulManyFn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			mulGeneric(dst[off:off+len(tail)], in[off:off+len(tail)], tail)
		}
	}
}

func mulMany64(dst, in, common []float64, k int) {
	n := len(common)
	nv := n &^ 7
	if mulMany64Fn == nil || nv == 0 {
		mulMany64Generic(dst, in, common, k)
		return
	}
	mulMany64Fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			mul64Generic(dst[off:off+len(tail)], in[off:off+len(tail)], tail)
		}
	}
}

func distMany(dst, in, common []float32, k int) {
	n := len(common)
	nv := n &^ 15
	if distManyFn == nil || nv == 0 {
		distManyGeneric(dst, in, common, k)
		return
	}
	distManyFn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			dst[r] += distGeneric(in[off:off+len(tail)], tail)
		}
	}
}

func distMany64(dst, in, common []float64, k int) {
	n := len(common)
	nv := n &^ 7
	if distMany64Fn == nil || nv == 0 {
		distMany64Generic(dst, in, common, k)
		return
	}
	distMany64Fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			dst[r] += dist64Generic(in[off:off+len(tail)], tail)
		}
	}
}

//go:noescape
func distSSE2(a, b []float32) float32

//go:noescape
func distAVX2(a, b []float32) float32

//go:noescape
func distAVX512(a, b []float32) float32

//go:noescape
func dist64SSE2(a, b []float64) float64

//go:noescape
func dist64AVX2(a, b []float64) float64

//go:noescape
func dist64AVX512(a, b []float64) float64

//go:noescape
func mulManySSE2(dst, in, common []float32, k int)

//go:noescape
func mulManyAVX2(dst, in, common []float32, k int)

//go:noescape
func mulManyAVX512(dst, in, common []float32, k int)

//go:noescape
func mulMany64SSE2(dst, in, common []float64, k int)

//go:noescape
func mulMany64AVX2(dst, in, common []float64, k int)

//go:noescape
func mulMany64AVX512(dst, in, common []float64, k int)

//go:noescape
func distManySSE2(dst, in, common []float32, k int)

//go:noescape
func distManyAVX2(dst, in, common []float32, k int)

//go:noescape
func distManyAVX512(dst, in, common []float32, k int)

//go:noescape
func distMany64SSE2(dst, in, common []float64, k int)

//go:noescape
func distMany64AVX2(dst, in, common []float64, k int)

//go:noescape
func distMany64AVX512(dst, in, common []float64, k int)
