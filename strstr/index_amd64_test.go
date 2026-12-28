//go:build amd64 && gc && !purego && !appengine

package strstr

import (
	"testing"

	"golang.org/x/sys/cpu"
)

func TestIndex(t *testing.T) {
	t.Run("generic", func(t *testing.T) { testfn(t, indexGeneric) })
	if cpu.X86.HasSSE2 {
		t.Run("sse2", func(t *testing.T) {
			testfn(t, indexSSE2)
			testfn(t, indexSmallSSE2)
		})
	}
	if cpu.X86.HasAVX2 {
		t.Run("avx2", func(t *testing.T) {
			testfn(t, indexAVX2)
			testfn(t, indexSmallAVX2)
		})
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		t.Run("avx512", func(t *testing.T) {
			testfn(t, indexAVX512)
			testfn(t, indexSmallAVX512)
		})
	}
}

func BenchmarkIndex(b *testing.B) {
	b.Run("generic", func(b *testing.B) { benchfn(b, indexGeneric) })
	if cpu.X86.HasSSE2 {
		b.Run("sse2", func(b *testing.B) {
			benchfn(b, func(s, sep []byte) int {
				if len(s) <= smallLimit {
					return indexSmallSSE2(s, sep)
				}
				return indexSSE2(s, sep)
			})
		})
	}
	if cpu.X86.HasAVX2 {
		b.Run("avx2", func(b *testing.B) {
			benchfn(b, func(s, sep []byte) int {
				if len(s) <= smallLimit {
					return indexSmallAVX2(s, sep)
				}
				return indexAVX2(s, sep)
			})
		})
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		b.Run("avx512", func(b *testing.B) {
			benchfn(b, func(s, sep []byte) int {
				if len(s) <= smallLimit {
					return indexSmallAVX512(s, sep)
				}
				return indexAVX512(s, sep)
			})
		})
	}
}
