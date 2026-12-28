//go:build amd64 && gc && !purego && !appengine

package strstr

import "golang.org/x/sys/cpu"

const smallLimit = 64 << 10

var (
	funcAMD64      func(s, sep []byte) int
	smallFuncAMD64 func(s, sep []byte) int
)

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		funcAMD64 = indexAVX512
		smallFuncAMD64 = indexSmallAVX512
		return
	}
	if cpu.X86.HasAVX2 {
		funcAMD64 = indexAVX2
		smallFuncAMD64 = indexSmallAVX2
		return
	}
	if cpu.X86.HasSSE2 {
		funcAMD64 = indexSSE2
		smallFuncAMD64 = indexSmallSSE2
		return
	}
	funcAMD64 = indexGeneric
}

func index(s, sep []byte) int {
	if smallFuncAMD64 != nil && len(s) <= smallLimit {
		return smallFuncAMD64(s, sep)
	}
	return funcAMD64(s, sep)
}

//go:noescape
func indexSSE2(s, sep []byte) int

//go:noescape
func indexAVX2(s, sep []byte) int

//go:noescape
func indexAVX512(s, sep []byte) int

//go:noescape
func indexSmallSSE2(s, sep []byte) int

//go:noescape
func indexSmallAVX2(s, sep []byte) int

//go:noescape
func indexSmallAVX512(s, sep []byte) int
