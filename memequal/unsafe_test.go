//go:build amd64 && gc && !purego && !appengine

package memequal

import (
	"strconv"
	"testing"
	"unsafe"
)

func TestEqualUnsafe(t *testing.T) {
	t.Run("bytes", func(t *testing.T) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) {
				_ = st.a[len(st.a)-1]
				r := EqualUnsafe(unsafe.Pointer(&st.a[0]), unsafe.Pointer(&st.b[0]), len(st.a))
				if r != st.result {
					t.Errorf("mismatch found: need %v got %v", st.result, r)
				}
			})
		}
	})
	t.Run("uint64", func(t *testing.T) {
		for i := 0; i < len(stages); i++ {
			st := stages[i]
			t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) {
				_ = st.a[len(st.a)-1]
				r := EqualUnsafe(unsafe.Pointer(&st.a[0]), unsafe.Pointer(&st.b[0]), len(st.a)*8)
				if r != st.result {
					t.Errorf("mismatch found: need %v got %v", st.result, r)
				}
			})
		}
	})
}

func BenchmarkEqualUnsafe(b *testing.B) {
	b.Run("bytes", func(b *testing.B) {
		for i := 0; i < len(bstages); i++ {
			st := bstages[i]
			b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.a)))
				pa, pb := unsafe.Pointer(&st.a[0]), unsafe.Pointer(&st.b[0])
				for j := 0; j < b.N; j++ {
					EqualUnsafe(pa, pb, len(st.a))
				}
			})
		}
	})
	b.Run("uint64", func(b *testing.B) {
		for i := 0; i < len(stages); i++ {
			st := stages[i]
			b.Run(strconv.Itoa(len(st.a)), func(b *testing.B) {
				b.ReportAllocs()
				b.SetBytes(int64(len(st.a) * 8))
				pa, pb := unsafe.Pointer(&st.a[0]), unsafe.Pointer(&st.b[0])
				for j := 0; j < b.N; j++ {
					EqualUnsafe(pa, pb, len(st.a)*8)
				}
			})
		}
	})
}
