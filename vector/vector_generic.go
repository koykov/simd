//go:build !amd64 || appengine || !gc || purego

package vector

func dist(a, b []float32) float32 {
	return distGeneric(a, b)
}

func dist64(a, b []float64) float64 {
	return dist64Generic(a, b)
}

func mulMany(dst, in, common []float32, k int) {
	mulManyGeneric(dst, in, common, k)
}

func mulMany64(dst, in, common []float64, k int) {
	mulMany64Generic(dst, in, common, k)
}

func distMany(dst, in, common []float32, k int) {
	distManyGeneric(dst, in, common, k)
}

func distMany64(dst, in, common []float64, k int) {
	distMany64Generic(dst, in, common, k)
}
