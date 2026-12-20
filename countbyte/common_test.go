package countbyte

import (
	"strconv"
	"testing"
)

type stage struct {
	data []byte
	n    int
}

var (
	stages   []stage
	stages64 []stage
)

func init() {
	stages = append(stages, stage{n: 0})
	for i := 1; i < 1e9; i *= 10 {
		data := make([]byte, i)
		var n int
		for j := range data {
			if j%7 == 0 {
				data[j] = 'X'
			} else {
				data[j] = byte(j)
			}
			if data[j] == 'X' {
				n++
			}
		}
		stages = append(stages, stage{data: data, n: n})
	}
	for i := 0; i < 64; i++ {
		data := make([]byte, 64)
		data[i] = 'X'
		stages64 = append(stages64, stage{data: data, n: 1})
	}
}

func testfn(t *testing.T, fn func([]byte, byte) int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.data)), func(t *testing.T) {
			n := countcall(fn, st.data, 'X')
			if n != st.n {
				t.Errorf("got %d, want %d", n, st.n)
			}
		})
	}
}

func testfn64(t *testing.T, fn func([]byte, byte) int) {
	for i := 0; i < len(stages64); i++ {
		st := &stages64[i]
		t.Run(strconv.Itoa(len(st.data)), func(t *testing.T) {
			n := countcall(fn, st.data, 'X')
			if n != st.n {
				t.Errorf("got %d, want %d", n, st.n)
			}
		})
	}
}

func benchfn(b *testing.B, fn func([]byte, byte) int) {
	for i := 0; i < len(stages); i++ {
		st := &stages[i]
		b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.data)))
			for i := 0; i < b.N; i++ {
				countcall(fn, st.data, 'X')
			}
		})
	}
}
