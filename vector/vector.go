package vector

// Dist returns the squared Euclidean distance between a and b.
// The shorter slice length is used.
func Dist(a, b []float32) float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	return dist(a[:n], b[:n])
}

// Dist64 returns the squared Euclidean distance between a and b.
// The shorter slice length is used.
func Dist64(a, b []float64) float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	if n == 0 {
		return 0
	}
	return dist64(a[:n], b[:n])
}

// Mul multiplies a and b element-wise into dst and returns the extended dst.
// The shorter slice length is used.
func Mul(dst, a, b []float32) []float32 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	dst = grow32(dst, n)
	if n == 0 {
		return dst
	}
	mulMany(dst, a[:n], b[:n], 1)
	return dst
}

// Mul64 multiplies a and b element-wise into dst and returns the extended dst.
// The shorter slice length is used.
func Mul64(dst, a, b []float64) []float64 {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	dst = grow64(dst, n)
	if n == 0 {
		return dst
	}
	mulMany64(dst, a[:n], b[:n], 1)
	return dst
}

// DistMany writes the squared Euclidean distance from each complete row of in
// to common and returns the extended dst. The row length is the shorter of
// len(common) and len(in); a trailing partial row is ignored.
func DistMany(dst, in, common []float32) []float32 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow32(dst, 0)
	}
	k := len(in) / n
	dst = grow32(dst, k)
	distMany(dst, in[:k*n], common[:n], k)
	return dst
}

// DistMany64 writes the squared Euclidean distance from each complete row of in
// to common and returns the extended dst. The row length is the shorter of
// len(common) and len(in); a trailing partial row is ignored.
func DistMany64(dst, in, common []float64) []float64 {
	n := len(common)
	if len(in) < n {
		n = len(in)
	}
	if n == 0 {
		return grow64(dst, 0)
	}
	k := len(in) / n
	dst = grow64(dst, k)
	distMany64(dst, in[:k*n], common[:n], k)
	return dst
}

// MulMany multiplies each complete row of in by common, writes the result to
// dst and returns the extended dst. The row length is the shorter of
// len(common) and len(in); a trailing partial row is ignored.
func MulMany(dst, in, common []float32) []float32 {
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
	mulMany(dst, in[:m], common[:n], k)
	return dst
}

// MulMany64 multiplies each complete row of in by common, writes the result to
// dst and returns the extended dst. The row length is the shorter of
// len(common) and len(in); a trailing partial row is ignored.
func MulMany64(dst, in, common []float64) []float64 {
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
	mulMany64(dst, in[:m], common[:n], k)
	return dst
}

func grow32(dst []float32, n int) []float32 {
	if cap(dst) >= n {
		return dst[:n]
	}
	return make([]float32, n)
}

func grow64(dst []float64, n int) []float64 {
	if cap(dst) >= n {
		return dst[:n]
	}
	return make([]float64, n)
}

func distGeneric(a, b []float32) float32 {
	var s float32
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func dist64Generic(a, b []float64) float64 {
	var s float64
	for i := range a {
		d := a[i] - b[i]
		s += d * d
	}
	return s
}

func mulGeneric(dst, a, b []float32) {
	for i := range a {
		dst[i] = a[i] * b[i]
	}
}

func mul64Generic(dst, a, b []float64) {
	for i := range a {
		dst[i] = a[i] * b[i]
	}
}

func distManyGeneric(dst, in, common []float32, k int) {
	n := len(common)
	for r := 0; r < k; r++ {
		off := r * n
		dst[r] = distGeneric(in[off:off+n], common)
	}
}

func distMany64Generic(dst, in, common []float64, k int) {
	n := len(common)
	for r := 0; r < k; r++ {
		off := r * n
		dst[r] = dist64Generic(in[off:off+n], common)
	}
}

func mulManyGeneric(dst, in, common []float32, k int) {
	n := len(common)
	for r := 0; r < k; r++ {
		off := r * n
		mulGeneric(dst[off:off+n], in[off:off+n], common)
	}
}

func mulMany64Generic(dst, in, common []float64, k int) {
	n := len(common)
	for r := 0; r < k; r++ {
		off := r * n
		mul64Generic(dst[off:off+n], in[off:off+n], common)
	}
}
