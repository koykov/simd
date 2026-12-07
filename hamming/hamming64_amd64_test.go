//go:build amd64 && gc && !purego && !appengine

package hamming

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestDistance64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn(t, hammingGeneric) })
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		t.Run("sse2", func(t *testing.T) { testfn(t, hammingSSE2) })
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		t.Run("avx2", func(t *testing.T) { testfn(t, hammingAVX2) })
	}
	if cpu.X86.HasAVX512VPOPCNTDQ {
		t.Run("avx512", func(t *testing.T) { testfn(t, hammingAVX512) })
	}
}

func BenchmarkDistance64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, hammingGeneric) })
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		b.Run("sse2", func(b *testing.B) { benchfn(b, hammingSSE2) })
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		b.Run("avx2", func(b *testing.B) { benchfn(b, hammingAVX2) })
	}
	if cpu.X86.HasAVX512VPOPCNTDQ {
		b.Run("avx512", func(b *testing.B) { benchfn(b, hammingAVX512) })
	}
}
