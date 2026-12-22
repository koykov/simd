//go:build amd64 && gc && !purego && !appengine

package vector

import (
	"strconv"
	"testing"

	"golang.org/x/sys/cpu"
)

func TestDist(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testDist32(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testDist32(t, distSSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testDist32(t, distAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testDist32(t, distAVX512) })
	}
}

func TestDist64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testDist64(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testDist64(t, dist64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testDist64(t, dist64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testDist64(t, dist64AVX512) })
	}
}

func TestMul(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testMul32(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testMul32(t, mulManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testMul32(t, mulManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testMul32(t, mulManyAVX512) })
	}
}

func TestMul64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testMul64(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testMul64(t, mulMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testMul64(t, mulMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testMul64(t, mulMany64AVX512) })
	}
}

func TestDistMany(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testDistMany32(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testDistMany32(t, distManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testDistMany32(t, distManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testDistMany32(t, distManyAVX512) })
	}
}

func TestDistMany64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testDistMany64(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testDistMany64(t, distMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testDistMany64(t, distMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testDistMany64(t, distMany64AVX512) })
	}
}

func TestMulMany(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testMulMany32(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testMulMany32(t, mulManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testMulMany32(t, mulManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testMulMany32(t, mulManyAVX512) })
	}
}

func TestMulMany64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testMulMany64(t, nil) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) { testMulMany64(t, mulMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) { testMulMany64(t, mulMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) { testMulMany64(t, mulMany64AVX512) })
	}
}

func benchDist32(b *testing.B, fn dist32SingleFn) {
	for i := range stages32 {
		st := stages32[i]
		b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.a) * 4))
			for j := 0; j < b.N; j++ {
				_ = distCall32(fn, st.a, st.b)
			}
		})
	}
}

func benchDist64(b *testing.B, fn dist64SingleFn) {
	for i := range stages64 {
		st := stages64[i]
		b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.a) * 8))
			for j := 0; j < b.N; j++ {
				_ = distCall64(fn, st.a, st.b)
			}
		})
	}
}

func benchMul32(b *testing.B, fn mul32Fn) {
	for i := range stages32 {
		st := stages32[i]
		b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
			dst := make([]float32, len(st.a))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.a) * 4))
			for j := 0; j < b.N; j++ {
				dst = mulCall32(fn, dst, st.a, st.b)
			}
		})
	}
}

func benchMul64(b *testing.B, fn mul64Fn) {
	for i := range stages64 {
		st := stages64[i]
		b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
			dst := make([]float64, len(st.a))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.a) * 8))
			for j := 0; j < b.N; j++ {
				dst = mulCall64(fn, dst, st.a, st.b)
			}
		})
	}
}

func benchDistMany32(b *testing.B, fn dist32ManyFn) {
	for i := range stages32 {
		st := stages32[i]
		b.Run(strconv.Itoa(len(st.common)), func(b *testing.B) {
			dst := make([]float32, st.k)
			b.ReportAllocs()
			b.SetBytes(int64(len(st.in) * 4))
			for j := 0; j < b.N; j++ {
				dst = distManyCall32(fn, dst, st.in, st.common)
			}
		})
	}
}

func benchDistMany64(b *testing.B, fn dist64ManyFn) {
	for i := range stages64 {
		st := stages64[i]
		b.Run(strconv.Itoa(len(st.common)), func(b *testing.B) {
			dst := make([]float64, st.k)
			b.ReportAllocs()
			b.SetBytes(int64(len(st.in) * 8))
			for j := 0; j < b.N; j++ {
				dst = distManyCall64(fn, dst, st.in, st.common)
			}
		})
	}
}

func benchMulMany32(b *testing.B, fn mul32Fn) {
	for i := range stages32 {
		st := stages32[i]
		b.Run(strconv.Itoa(len(st.common)), func(b *testing.B) {
			dst := make([]float32, len(st.in))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.in) * 4))
			for j := 0; j < b.N; j++ {
				dst = mulManyCall32(fn, dst, st.in, st.common)
			}
		})
	}
}

func benchMulMany64(b *testing.B, fn mul64Fn) {
	for i := range stages64 {
		st := stages64[i]
		b.Run(strconv.Itoa(len(st.common)), func(b *testing.B) {
			dst := make([]float64, len(st.in))
			b.ReportAllocs()
			b.SetBytes(int64(len(st.in) * 8))
			for j := 0; j < b.N; j++ {
				dst = mulManyCall64(fn, dst, st.in, st.common)
			}
		})
	}
}

func BenchmarkDist(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchDist32(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchDist32(b, distSSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchDist32(b, distAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchDist32(b, distAVX512) })
	}
}

func BenchmarkDist64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchDist64(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchDist64(b, dist64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchDist64(b, dist64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchDist64(b, dist64AVX512) })
	}
}

func BenchmarkMul(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchMul32(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchMul32(b, mulManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchMul32(b, mulManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchMul32(b, mulManyAVX512) })
	}
}

func BenchmarkMul64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchMul64(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchMul64(b, mulMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchMul64(b, mulMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchMul64(b, mulMany64AVX512) })
	}
}

func BenchmarkDistMany(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchDistMany32(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchDistMany32(b, distManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchDistMany32(b, distManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchDistMany32(b, distManyAVX512) })
	}
}

func BenchmarkDistMany64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchDistMany64(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchDistMany64(b, distMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchDistMany64(b, distMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchDistMany64(b, distMany64AVX512) })
	}
}

func BenchmarkMulMany(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchMulMany32(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchMulMany32(b, mulManySSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchMulMany32(b, mulManyAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchMulMany32(b, mulManyAVX512) })
	}
}

func BenchmarkMulMany64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchMulMany64(b, nil) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchMulMany64(b, mulMany64SSE2) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchMulMany64(b, mulMany64AVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchMulMany64(b, mulMany64AVX512) })
	}
}
