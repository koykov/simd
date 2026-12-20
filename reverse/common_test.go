package reverse

import (
	"strconv"
	"testing"
)

type stage struct {
	data []byte
}

var (
	stages   []stage
	stages64 []stage
)

func init() {
	for i := 1; i < 1e9; i *= 10 {
		data := make([]byte, i)
		for j := range data {
			data[j] = byte(j)
		}
		stages = append(stages, stage{data: data})
	}
	for i := 0; i < 130; i++ {
		data := make([]byte, i)
		for j := range data {
			data[j] = byte(j)
		}
		stages64 = append(stages64, stage{data: data})
	}
}

func check(t *testing.T, b []byte) {
	n := len(b)
	for i := range b {
		if want := byte(n - 1 - i); b[i] != want {
			t.Fatalf("index %d: got %d, want %d", i, b[i], want)
		}
	}
}

func testfn(t *testing.T, fn func([]byte)) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.data)), func(t *testing.T) {
			b := make([]byte, len(st.data))
			copy(b, st.data)
			fn(b)
			check(t, b)
		})
	}
}

func testfn64(t *testing.T, fn func([]byte)) {
	for i := 0; i < len(stages64); i++ {
		st := &stages64[i]
		t.Run(strconv.Itoa(len(st.data)), func(t *testing.T) {
			b := make([]byte, len(st.data))
			copy(b, st.data)
			fn(b)
			check(t, b)
		})
	}
}

func benchfn(b *testing.B, fn func([]byte)) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.data)))
			for i := 0; i < b.N; i++ {
				fn(st.data)
			}
		})
	}
}
