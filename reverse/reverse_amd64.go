//go:build amd64 && gc && !purego && !appengine

package reverse

import "golang.org/x/sys/cpu"

var funcAMD64 func([]byte)

func init() {
	if cpu.X86.HasAVX512F && cpu.X86.HasAVX512BW && cpu.X86.HasAVX512VL {
		funcAMD64 = reverseAVX512
		return
	}
	if cpu.X86.HasAVX2 {
		funcAMD64 = reverseAVX2
		return
	}
	if cpu.X86.HasSSSE3 {
		funcAMD64 = reverseSSSE3
		return
	}
	if cpu.X86.HasSSE2 {
		funcAMD64 = reverseSSE2
		return
	}
	funcAMD64 = reverseGeneric
}

func reverse(b []byte) {
	funcAMD64(b)
}

//go:noescape
func reverseSSE2(b []byte)

//go:noescape
func reverseSSSE3(b []byte)

//go:noescape
func reverseAVX2(b []byte)

//go:noescape
func reverseAVX512(b []byte)
