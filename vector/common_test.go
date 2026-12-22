package vector

import (
	"math"
	"strconv"
	"testing"
)

type stage32 struct {
	a, b   []float32
	in     []float32
	common []float32
	k      int
}

type stage64 struct {
	a, b   []float64
	in     []float64
	common []float64
	k      int
}

type (
	mul32Fn        func(dst, in, common []float32, k int)
	mul64Fn        func(dst, in, common []float64, k int)
	dist32ManyFn   func(dst, in, common []float32, k int)
	dist64ManyFn   func(dst, in, common []float64, k int)
	dist32SingleFn func(a, b []float32) float32
	dist64SingleFn func(a, b []float64) float64
)

var (
	stages32 []stage32
	stages64 []stage64
	small32  []stage32
	small64  []stage64
)

const manyRows = 5

func newStage32(n, k int) stage32 {
	st := stage32{
		a:      make([]float32, n),
		b:      make([]float32, n),
		in:     make([]float32, n*k),
		common: make([]float32, n),
		k:      k,
	}
	for i := range st.a {
		st.a[i] = float32((i*37)%101-50) / 16
		st.b[i] = float32((i*53)%97-48) / 16
		st.common[i] = float32((i*61)%83-41) / 8
	}
	for i := range st.in {
		st.in[i] = float32((i*29)%89-44) / 8
	}
	return st
}

func newStage64(n, k int) stage64 {
	st := stage64{
		a:      make([]float64, n),
		b:      make([]float64, n),
		in:     make([]float64, n*k),
		common: make([]float64, n),
		k:      k,
	}
	for i := range st.a {
		st.a[i] = float64((i*37)%101-50) / 16
		st.b[i] = float64((i*53)%97-48) / 16
		st.common[i] = float64((i*61)%83-41) / 8
	}
	for i := range st.in {
		st.in[i] = float64((i*29)%89-44) / 8
	}
	return st
}

func init() {
	for i := 1; i <= 100000; i *= 10 {
		stages32 = append(stages32, newStage32(i, manyRows))
		stages64 = append(stages64, newStage64(i, manyRows))
	}
	for i := 0; i <= 40; i++ {
		small32 = append(small32, newStage32(i, manyRows))
		small64 = append(small64, newStage64(i, manyRows))
	}
}

func refDist32(a, b []float32) float32 {
	var s float32
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func refDist64(a, b []float64) float64 {
	var s float64
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func close32(got, want float32) bool {
	d := math.Abs(float64(got - want))
	return d <= 1e-3*math.Max(1, math.Abs(float64(want)))
}

func close64(got, want float64) bool {
	d := math.Abs(got - want)
	return d <= 1e-9*math.Max(1, math.Abs(want))
}

func mulManyWith(fn mul32Fn, dst, in, common []float32, k int) {
	n := len(common)
	nv := n &^ 15
	if fn == nil || nv == 0 {
		mulManyGeneric(dst, in, common, k)
		return
	}
	fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			mulGeneric(dst[off:off+len(tail)], in[off:off+len(tail)], tail)
		}
	}
}

func mul64ManyWith(fn mul64Fn, dst, in, common []float64, k int) {
	n := len(common)
	nv := n &^ 7
	if fn == nil || nv == 0 {
		mulMany64Generic(dst, in, common, k)
		return
	}
	fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			mul64Generic(dst[off:off+len(tail)], in[off:off+len(tail)], tail)
		}
	}
}

func distManyWith(fn dist32ManyFn, dst, in, common []float32, k int) {
	n := len(common)
	nv := n &^ 15
	if fn == nil || nv == 0 {
		distManyGeneric(dst, in, common, k)
		return
	}
	fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			dst[r] += distGeneric(in[off:off+len(tail)], tail)
		}
	}
}

func dist64ManyWith(fn dist64ManyFn, dst, in, common []float64, k int) {
	n := len(common)
	nv := n &^ 7
	if fn == nil || nv == 0 {
		distMany64Generic(dst, in, common, k)
		return
	}
	fn(dst, in, common, k)
	if nv < n {
		tail := common[nv:]
		for r := 0; r < k; r++ {
			off := r*n + nv
			dst[r] += dist64Generic(in[off:off+len(tail)], tail)
		}
	}
}

func distCall32(fn dist32SingleFn, a, b []float32) float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	a, b = a[:n], b[:n]
	nv := n &^ 15
	if fn == nil || nv == 0 {
		return distGeneric(a, b)
	}
	s := fn(a[:nv], b[:nv])
	if nv < n {
		s += distGeneric(a[nv:], b[nv:])
	}
	return s
}

func distCall64(fn dist64SingleFn, a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	a, b = a[:n], b[:n]
	nv := n &^ 7
	if fn == nil || nv == 0 {
		return dist64Generic(a, b)
	}
	s := fn(a[:nv], b[:nv])
	if nv < n {
		s += dist64Generic(a[nv:], b[nv:])
	}
	return s
}

func mulCall32(fn mul32Fn, dst, a, b []float32) []float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	dst = grow32(dst, n)
	if n == 0 {
		return dst
	}
	mulManyWith(fn, dst, a[:n], b[:n], 1)
	return dst
}

func mulCall64(fn mul64Fn, dst, a, b []float64) []float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	dst = grow64(dst, n)
	if n == 0 {
		return dst
	}
	mul64ManyWith(fn, dst, a[:n], b[:n], 1)
	return dst
}

func distManyCall32(fn dist32ManyFn, dst, in, common []float32) []float32 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow32(dst, 0)
	}
	k := len(in) / n
	dst = grow32(dst, k)
	distManyWith(fn, dst, in[:k*n], common[:n], k)
	return dst
}

func distManyCall64(fn dist64ManyFn, dst, in, common []float64) []float64 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow64(dst, 0)
	}
	k := len(in) / n
	dst = grow64(dst, k)
	dist64ManyWith(fn, dst, in[:k*n], common[:n], k)
	return dst
}

func mulManyCall32(fn mul32Fn, dst, in, common []float32) []float32 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow32(dst, 0)
	}
	k := len(in) / n
	m := k * n
	dst = grow32(dst, m)
	mulManyWith(fn, dst, in[:m], common[:n], k)
	return dst
}

func mulManyCall64(fn mul64Fn, dst, in, common []float64) []float64 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow64(dst, 0)
	}
	k := len(in) / n
	m := k * n
	dst = grow64(dst, m)
	mul64ManyWith(fn, dst, in[:m], common[:n], k)
	return dst
}

func testDist32(t *testing.T, fn dist32SingleFn) {
	run := func(t *testing.T, st stage32) {
		got := distCall32(fn, st.a, st.b)
		want := refDist32(st.a, st.b)
		if !close32(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
	for i := range stages32 {
		st := stages32[i]
		t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
	for i := range small32 {
		st := small32[i]
		t.Run("small/"+strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
}

func testDist64(t *testing.T, fn dist64SingleFn) {
	run := func(t *testing.T, st stage64) {
		got := distCall64(fn, st.a, st.b)
		want := refDist64(st.a, st.b)
		if !close64(got, want) {
			t.Errorf("got %v, want %v", got, want)
		}
	}
	for i := range stages64 {
		st := stages64[i]
		t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
	for i := range small64 {
		st := small64[i]
		t.Run("small/"+strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
}

func testMul32(t *testing.T, fn mul32Fn) {
	run := func(t *testing.T, st stage32) {
		got := mulCall32(fn, nil, st.a, st.b)
		if len(got) != len(st.a) {
			t.Fatalf("len = %d, want %d", len(got), len(st.a))
		}
		for i := range got {
			if want := st.a[i] * st.b[i]; got[i] != want {
				t.Fatalf("index %d: got %v, want %v", i, got[i], want)
			}
		}
	}
	for i := range stages32 {
		st := stages32[i]
		t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
	for i := range small32 {
		st := small32[i]
		t.Run("small/"+strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
}

func testMul64(t *testing.T, fn mul64Fn) {
	run := func(t *testing.T, st stage64) {
		got := mulCall64(fn, nil, st.a, st.b)
		if len(got) != len(st.a) {
			t.Fatalf("len = %d, want %d", len(got), len(st.a))
		}
		for i := range got {
			if want := st.a[i] * st.b[i]; got[i] != want {
				t.Fatalf("index %d: got %v, want %v", i, got[i], want)
			}
		}
	}
	for i := range stages64 {
		st := stages64[i]
		t.Run(strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
	for i := range small64 {
		st := small64[i]
		t.Run("small/"+strconv.Itoa(len(st.a)), func(t *testing.T) { run(t, st) })
	}
}

func testDistMany32(t *testing.T, fn dist32ManyFn) {
	run := func(t *testing.T, st stage32) {
		got := distManyCall32(fn, nil, st.in, st.common)
		n := len(st.common)
		if n > len(st.in) {
			n = len(st.in)
		}
		if n == 0 {
			if len(got) != 0 {
				t.Fatalf("len = %d, want 0", len(got))
			}
			return
		}
		k := len(st.in) / n
		if len(got) != k {
			t.Fatalf("len = %d, want %d", len(got), k)
		}
		for r := 0; r < k; r++ {
			off := r * n
			want := refDist32(st.in[off:off+n], st.common[:n])
			if !close32(got[r], want) {
				t.Fatalf("row %d: got %v, want %v", r, got[r], want)
			}
		}
	}
	for i := range stages32 {
		st := stages32[i]
		t.Run(strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
	for i := range small32 {
		st := small32[i]
		t.Run("small/"+strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
}

func testDistMany64(t *testing.T, fn dist64ManyFn) {
	run := func(t *testing.T, st stage64) {
		got := distManyCall64(fn, nil, st.in, st.common)
		n := len(st.common)
		if n > len(st.in) {
			n = len(st.in)
		}
		if n == 0 {
			if len(got) != 0 {
				t.Fatalf("len = %d, want 0", len(got))
			}
			return
		}
		k := len(st.in) / n
		if len(got) != k {
			t.Fatalf("len = %d, want %d", len(got), k)
		}
		for r := 0; r < k; r++ {
			off := r * n
			want := refDist64(st.in[off:off+n], st.common[:n])
			if !close64(got[r], want) {
				t.Fatalf("row %d: got %v, want %v", r, got[r], want)
			}
		}
	}
	for i := range stages64 {
		st := stages64[i]
		t.Run(strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
	for i := range small64 {
		st := small64[i]
		t.Run("small/"+strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
}

func testMulMany32(t *testing.T, fn mul32Fn) {
	run := func(t *testing.T, st stage32) {
		got := mulManyCall32(fn, nil, st.in, st.common)
		n := len(st.common)
		if n > len(st.in) {
			n = len(st.in)
		}
		if n == 0 {
			if len(got) != 0 {
				t.Fatalf("len = %d, want 0", len(got))
			}
			return
		}
		k := len(st.in) / n
		m := k * n
		if len(got) != m {
			t.Fatalf("len = %d, want %d", len(got), m)
		}
		for i := 0; i < m; i++ {
			if want := st.in[i] * st.common[i%n]; got[i] != want {
				t.Fatalf("index %d: got %v, want %v", i, got[i], want)
			}
		}
	}
	for i := range stages32 {
		st := stages32[i]
		t.Run(strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
	for i := range small32 {
		st := small32[i]
		t.Run("small/"+strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
}

func testMulMany64(t *testing.T, fn mul64Fn) {
	run := func(t *testing.T, st stage64) {
		got := mulManyCall64(fn, nil, st.in, st.common)
		n := len(st.common)
		if n > len(st.in) {
			n = len(st.in)
		}
		if n == 0 {
			if len(got) != 0 {
				t.Fatalf("len = %d, want 0", len(got))
			}
			return
		}
		k := len(st.in) / n
		m := k * n
		if len(got) != m {
			t.Fatalf("len = %d, want %d", len(got), m)
		}
		for i := 0; i < m; i++ {
			if want := st.in[i] * st.common[i%n]; got[i] != want {
				t.Fatalf("index %d: got %v, want %v", i, got[i], want)
			}
		}
	}
	for i := range stages64 {
		st := stages64[i]
		t.Run(strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
	for i := range small64 {
		st := small64[i]
		t.Run("small/"+strconv.Itoa(len(st.common)), func(t *testing.T) { run(t, st) })
	}
}
