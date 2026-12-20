//go:build amd64 && gc && !purego && !appengine

package countbyte

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestCount(t *testing.T) {
	t.Run("generic", func(t *testing.T) {
		testfn(t, countbyteGeneric)
		testfn64(t, countbyteGeneric)
	})
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		t.Run("sse2", func(t *testing.T) {
			testfn(t, countbyteSSE2)
			testfn64(t, countbyteSSE2)
		})
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		t.Run("avx2", func(t *testing.T) {
			testfn(t, countbyteAVX2)
			testfn64(t, countbyteAVX2)
		})
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL && cpu.X86.HasPOPCNT {
		t.Run("avx512", func(t *testing.T) {
			testfn(t, countbyteAVX512)
			testfn64(t, countbyteAVX512)
		})
	}
}

func BenchmarkCount(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, countbyteGeneric) })
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		b.Run("sse2", func(b *testing.B) { benchfn(b, countbyteSSE2) })
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		b.Run("avx2", func(b *testing.B) { benchfn(b, countbyteAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL && cpu.X86.HasPOPCNT {
		b.Run("avx512", func(b *testing.B) { benchfn(b, countbyteAVX512) })
	}
}
