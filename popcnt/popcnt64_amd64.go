//go:build amd64 && gc && !purego && !appengine

package popcnt

import "golang.org/x/sys/cpu"

var funcAMD64 func([]uint64) uint64

func init() {
	if cpu.X86.HasAVX512VPOPCNTDQ {
		funcAMD64 = countAVX512
		return
	}
	if cpu.X86.HasAVX2 && cpu.X86.HasPOPCNT {
		funcAMD64 = countAVX2
		return
	}
	if cpu.X86.HasSSE2 && cpu.X86.HasPOPCNT {
		funcAMD64 = countSSE2
		return
	}
	funcAMD64 = countGeneric
}

func count(data []uint64) uint64 {
	return funcAMD64(data)
}

//go:noescape
func countSSE2(data []uint64) uint64

//go:noescape
func countAVX2(data []uint64) uint64

//go:noescape
func countAVX512(data []uint64) uint64
