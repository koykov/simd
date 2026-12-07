//go:build amd64 && gc && !purego && !appengine

package popcnt

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestCount64(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn(t, countGeneric) })
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		t.Run("sse2", func(t *testing.T) { testfn(t, countSSE2) })
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		t.Run("avx2", func(t *testing.T) { testfn(t, countAVX2) })
	}
	if cpu.X86.HasAVX512VPOPCNTDQ {
		t.Run("avx512", func(t *testing.T) { testfn(t, countAVX512) })
	}
}

func BenchmarkCount64(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, countGeneric) })
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		b.Run("sse2", func(b *testing.B) { benchfn(b, countSSE2) })
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		b.Run("avx2", func(b *testing.B) { benchfn(b, countAVX2) })
	}
	if cpu.X86.HasAVX512VPOPCNTDQ {
		b.Run("avx512", func(b *testing.B) { benchfn(b, countAVX512) })
	}
}
