//go:build amd64 && gc && !purego && !appengine

package reverse

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestBytes(t *testing.T) {
	t.Run("generic", func(t *testing.T) {
		testfn(t, reverseGeneric)
		testfn64(t, reverseGeneric)
	})
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) {
			testfn(t, reverseSSE2)
			testfn64(t, reverseSSE2)
		})
	}
	if cpu.X86.HasSSSE3 {
		t.Run("ssse3", func(t *testing.T) {
			testfn(t, reverseSSSE3)
			testfn64(t, reverseSSSE3)
		})
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) {
			testfn(t, reverseAVX2)
			testfn64(t, reverseAVX2)
		})
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) {
			testfn(t, reverseAVX512)
			testfn64(t, reverseAVX512)
		})
	}
}

func BenchmarkBytes(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, reverseGeneric) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) { benchfn(b, reverseSSE2) })
	}
	if cpu.X86.HasSSSE3 {
		b.Run("ssse3", func(b *testing.B) { benchfn(b, reverseSSSE3) })
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) { benchfn(b, reverseAVX2) })
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) { benchfn(b, reverseAVX512) })
	}
}
