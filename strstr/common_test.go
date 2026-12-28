package strstr

import (
	"strconv"
	"testing"
)

type stage struct {
	data []byte
	sep  []byte
	pos  int
}

var stages []stage

func init() {
	for _, n := range []int{10, 32, 64, 128, 256, 512, 1 << 10, 2 << 10, 4 << 10, 4 << 20, 64 << 20} {
		data := make([]byte, n)
		data[n-1] = 'x'
		sep := make([]byte, 7)
		sep[len(sep)-1] = 'x'
		stages = append(stages, stage{data: data, sep: sep, pos: n - len(sep)})
	}
	for _, n := range []int{2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 15, 16, 17, 31, 32, 33, 63, 64, 65, 127, 128, 129, 200} {
		dataLen := 300 + n
		data := make([]byte, dataLen)
		for i := range data {
			data[i] = 'a'
		}
		sep := make([]byte, n)
		for i := range sep {
			sep[i] = byte(0x80 + (i*37)%64)
		}
		pos := 5 + n%17
		copy(data[pos:], sep)
		stages = append(stages, stage{data: data, sep: sep, pos: pos})
	}
	for _, n := range []int{501, 502} {
		data := make([]byte, n)
		for i := range data {
			data[i] = 'a'
		}
		stages = append(stages, stage{data: data, sep: make([]byte, 64), pos: -1})
	}
}

func testfn(t *testing.T, fn func(s, sep []byte) int) {
	for i := range stages {
		st := &stages[i]
		t.Run(strconv.Itoa(len(st.data)), func(t *testing.T) {
			pos := fn(st.data, st.sep)
			if pos != st.pos {
				t.Errorf("got %d, want %d", pos, st.pos)
			}
		})
	}
}

func benchfn(b *testing.B, fn func(s, sep []byte) int) {
	for i := range stages {
		st := &stages[i]
		b.Run(strconv.Itoa(len(st.data)), func(b *testing.B) {
			b.ReportAllocs()
			b.SetBytes(int64(len(st.data)))
			for j := 0; j < b.N; j++ {
				fn(st.data, st.sep)
			}
		})
	}
}
