//go:build amd64 && gc && !purego && !appengine

package countbyte

import "golang.org/x/sys/cpu"

var funcAMD64 func([]byte, byte) int

func init() {
	if !cpu.X86.HasPOPCNT {
		funcAMD64 = countbyteGeneric
		return
	}
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		funcAMD64 = countbyteAVX512
		return
	}
	if cpu.X86.HasAVX2 {
		funcAMD64 = countbyteAVX2
		return
	}
	if cpu.X86.HasSSE2 {
		funcAMD64 = countbyteSSE2
		return
	}
	funcAMD64 = countbyteGeneric
}

func countbyte(b []byte, x byte) int {
	return funcAMD64(b, x)
}

//go:noescape
func countbyteSSE2(b []byte, x byte) int

//go:noescape
func countbyteAVX2(b []byte, x byte) int

//go:noescape
func countbyteAVX512(b []byte, x byte) int
