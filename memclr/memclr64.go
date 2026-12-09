package memclr

// Clear64 clears array p.
func Clear64(p []uint64) {
	memclr64(p)
}

func memclr64Generic(p []uint64) {
	if len(p) == 0 {
		return
	}
	_ = p[len(p)-1]
	for i := 0; i < len(p); i++ {
		p[i] = 0
	}
}
