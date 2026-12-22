package vector

import (
	"math"
	"testing"
)

func TestLengths(t *testing.T) {
	a := []float32{1, 2, 3, 4, 5}
	b := []float32{10, 20, 30}
	dst := make([]float32, 0, 8)
	out := Mul(dst, a, b)
	if len(out) != 3 || cap(out) != 8 {
		t.Fatalf("len=%d cap=%d, want len=3 cap=8", len(out), cap(out))
	}
	for i, want := range []float32{10, 40, 90} {
		if out[i] != want {
			t.Fatalf("index %d: got %v, want %v", i, out[i], want)
		}
	}
	gotDist := Dist(a, b)
	wantDist := float32(81 + 324 + 729)
	if math.Abs(float64(gotDist-wantDist)) > 1e-4 {
		t.Fatalf("dist got %v, want %v", gotDist, wantDist)
	}
	if Dist(nil, nil) != 0 || Dist64(nil, nil) != 0 {
		t.Fatal("empty dist is not zero")
	}

	common := []float32{1, 2, 3, 4}
	in := []float32{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	mul := MulMany(nil, in, common)
	if len(mul) != 8 {
		t.Fatalf("mul many len = %d, want 8", len(mul))
	}
	for i, want := range []float32{1, 4, 9, 16, 5, 12, 21, 32} {
		if mul[i] != want {
			t.Fatalf("mul many index %d: got %v, want %v", i, mul[i], want)
		}
	}
	dist := DistMany(nil, in, common)
	if len(dist) != 2 {
		t.Fatalf("dist many len = %d, want 2", len(dist))
	}
	if dist[0] != 0 || math.Abs(float64(dist[1]-float32(16+16+16+16))) > 1e-4 {
		t.Fatalf("dist many got %v", dist)
	}

	short := []float32{1, 2}
	mul = MulMany(nil, short, common)
	if len(mul) != 2 || mul[0] != 1 || mul[1] != 4 {
		t.Fatalf("short mul many got %v", mul)
	}
	dist = DistMany(nil, short, common)
	if len(dist) != 1 || math.Abs(float64(dist[0]-float32(0+0))) > 1e-4 {
		t.Fatalf("short dist many got %v", dist)
	}

	if MulMany(nil, nil, common) != nil {
		t.Fatal("empty mul many is not nil")
	}
	if DistMany(nil, []float32{1}, nil) != nil {
		t.Fatal("empty dist many is not nil")
	}

	a64 := []float64{1, 2, 3, 4, 5}
	b64 := []float64{10, 20, 30}
	out64 := Mul64(nil, a64, b64)
	if len(out64) != 3 || out64[0] != 10 || out64[1] != 40 || out64[2] != 90 {
		t.Fatalf("mul64 got %v", out64)
	}
	common64 := []float64{1, 2, 3, 4}
	in64 := []float64{1, 2, 3, 4, 5, 6, 7, 8}
	mul64 := MulMany64(nil, in64, common64)
	if len(mul64) != 8 || mul64[4] != 5 || mul64[7] != 32 {
		t.Fatalf("mul many 64 got %v", mul64)
	}
	dist64 := DistMany64(nil, in64, common64)
	if len(dist64) != 2 || dist64[0] != 0 || math.Abs(dist64[1]-64) > 1e-9 {
		t.Fatalf("dist many 64 got %v", dist64)
	}
}
