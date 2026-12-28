#include "textflag.h"

// func indexSmallSSE2(s, sep []byte) int
TEXT ·indexSmallSSE2(SB), NOSPLIT, $0-56
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), DX
	MOVQ sep_base+24(FP), R8
	MOVQ sep_len+32(FP), R13
	CMPQ R13, $2
	JB   not_found
	CMPQ R13, DX
	JA   not_found
	SUBQ R13, DX
	INCQ DX
	XORQ BX, BX
	MOVB (R8), BL
	MOVD BX, X0
	PUNPCKLBW X0, X0
	PUNPCKLBW X0, X0
	PSHUFL $0, X0, X0
	XORQ BX, BX
	MOVB 1(R8), BL
	MOVD BX, X4
	PUNPCKLBW X4, X4
	PUNPCKLBW X4, X4
	PSHUFL $0, X4, X4
	XORQ BX, BX
	MOVB -1(R8)(R13*1), BL
	MOVD BX, X1
	PUNPCKLBW X1, X1
	PUNPCKLBW X1, X1
	PSHUFL $0, X1, X1
	MOVQ DX, R15
	ADDQ R13, R15
	DECQ R15
	CMPQ DX, $16
	JB   scalar_start
	XORQ DI, DI
s16_loop:
	LEAQ (SI)(DI*1), R9
	MOVOU -1(R9)(R13*1), X3
	PCMPEQB X1, X3
	MOVOU 1(R9), X5
	PCMPEQB X4, X5
	PAND X5, X3
	MOVOU (R9), X2
	PCMPEQB X0, X2
	PAND X2, X3
	PMOVMSKB X3, R11
	TESTL R11, R11
	JZ   s16_next
s16c_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
s16c_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   s16c_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  s16c_next
	ADDQ $8, BX
	JMP  s16c_v8
s16c_v4:
	CMPQ CX, $4
	JB   s16c_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  s16c_next
	ADDQ $4, BX
	SUBQ $4, CX
s16c_v2:
	CMPQ CX, $2
	JB   s16c_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  s16c_next
	ADDQ $2, BX
	SUBQ $2, CX
s16c_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  s16c_next
	JMP  found
s16c_next:
	TESTQ R11, R11
	JNZ  s16c_cand
	JMP  s16_next
s16_next:
	ADDQ $16, DI
	LEAQ 16(DI), R15
	CMPQ R15, DX
	JBE  s16_loop
	CMPQ DI, DX
	JAE  not_found
	MOVQ DX, DI
	SUBQ $16, DI
	LEAQ (SI)(DI*1), R9
	MOVOU -1(R9)(R13*1), X3
	PCMPEQB X1, X3
	MOVOU 1(R9), X5
	PCMPEQB X4, X5
	PAND X5, X3
	MOVOU (R9), X2
	PCMPEQB X0, X2
	PAND X2, X3
	PMOVMSKB X3, R11
	TESTL R11, R11
	JZ   not_found
s16t_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
s16t_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   s16t_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  s16t_next
	ADDQ $8, BX
	JMP  s16t_v8
s16t_v4:
	CMPQ CX, $4
	JB   s16t_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  s16t_next
	ADDQ $4, BX
	SUBQ $4, CX
s16t_v2:
	CMPQ CX, $2
	JB   s16t_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  s16t_next
	ADDQ $2, BX
	SUBQ $2, CX
s16t_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  s16t_next
	JMP  found
s16t_next:
	TESTQ R11, R11
	JNZ  s16t_cand
	JMP  not_found
scalar_start:
	XORQ DI, DI
st_loop:
	CMPQ DI, DX
	JAE  not_found
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
st_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   st_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  st_next
	ADDQ $8, BX
	JMP  st_v8
st_v4:
	CMPQ CX, $4
	JB   st_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  st_next
	ADDQ $4, BX
	SUBQ $4, CX
st_v2:
	CMPQ CX, $2
	JB   st_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  st_next
	ADDQ $2, BX
	SUBQ $2, CX
st_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  st_next
	JMP  found
st_next:
	INCQ DI
	CMPQ DI, DX
	JB   st_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	RET

// func indexSmallAVX2(s, sep []byte) int
TEXT ·indexSmallAVX2(SB), NOSPLIT, $0-56
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), DX
	MOVQ sep_base+24(FP), R8
	MOVQ sep_len+32(FP), R13
	CMPQ R13, $2
	JB   not_found
	CMPQ R13, DX
	JA   not_found
	SUBQ R13, DX
	INCQ DX
	XORQ BX, BX
	MOVB (R8), BL
	MOVD BX, X0
	VPBROADCASTB X0, Y0
	XORQ BX, BX
	MOVB 1(R8), BL
	MOVD BX, X4
	PUNPCKLBW X4, X4
	PUNPCKLBW X4, X4
	PSHUFL $0, X4, X4
	VPBROADCASTB X4, Y6
	XORQ BX, BX
	MOVB -1(R8)(R13*1), BL
	MOVD BX, X1
	VPBROADCASTB X1, Y1
	MOVQ DX, R15
	ADDQ R13, R15
	DECQ R15
	CMPQ DX, $32
	JB   try16
	XORQ DI, DI
b32_loop:
	LEAQ (SI)(DI*1), R9
	VMOVDQU -1(R9)(R13*1), Y3
	VPCMPEQB Y1, Y3, Y5
	VMOVDQU 1(R9), Y7
	VPCMPEQB Y6, Y7, Y7
	VPAND Y5, Y7, Y5
	VMOVDQU (R9), Y2
	VPCMPEQB Y0, Y2, Y4
	VPAND Y4, Y5, Y4
	VPMOVMSKB Y4, R11
	TESTL R11, R11
	JZ   b32_next
b32c_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
b32c_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   b32c_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  b32c_next
	ADDQ $8, BX
	JMP  b32c_v8
b32c_v4:
	CMPQ CX, $4
	JB   b32c_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  b32c_next
	ADDQ $4, BX
	SUBQ $4, CX
b32c_v2:
	CMPQ CX, $2
	JB   b32c_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  b32c_next
	ADDQ $2, BX
	SUBQ $2, CX
b32c_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  b32c_next
	JMP  found
b32c_next:
	TESTQ R11, R11
	JNZ  b32c_cand
	JMP  b32_next
b32_next:
	ADDQ $32, DI
	LEAQ 32(DI), R15
	CMPQ R15, DX
	JBE  b32_loop
	CMPQ DI, DX
	JAE  not_found
	MOVQ DX, DI
	SUBQ $32, DI
	LEAQ (SI)(DI*1), R9
	VMOVDQU -1(R9)(R13*1), Y3
	VPCMPEQB Y1, Y3, Y5
	VMOVDQU 1(R9), Y7
	VPCMPEQB Y6, Y7, Y7
	VPAND Y5, Y7, Y5
	VMOVDQU (R9), Y2
	VPCMPEQB Y0, Y2, Y4
	VPAND Y4, Y5, Y4
	VPMOVMSKB Y4, R11
	TESTL R11, R11
	JZ   not_found
b32t_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
b32t_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   b32t_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  b32t_next
	ADDQ $8, BX
	JMP  b32t_v8
b32t_v4:
	CMPQ CX, $4
	JB   b32t_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  b32t_next
	ADDQ $4, BX
	SUBQ $4, CX
b32t_v2:
	CMPQ CX, $2
	JB   b32t_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  b32t_next
	ADDQ $2, BX
	SUBQ $2, CX
b32t_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  b32t_next
	JMP  found
b32t_next:
	TESTQ R11, R11
	JNZ  b32t_cand
	JMP  not_found
try16:
	CMPQ DX, $16
	JB   scalar_start
	XORQ DI, DI
b16_loop:
	LEAQ (SI)(DI*1), R9
	MOVOU -1(R9)(R13*1), X3
	PCMPEQB X1, X3
	MOVOU 1(R9), X5
	PCMPEQB X4, X5
	PAND X5, X3
	MOVOU (R9), X2
	PCMPEQB X0, X2
	PAND X2, X3
	PMOVMSKB X3, R11
	TESTL R11, R11
	JZ   b16_next
b16c_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
b16c_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   b16c_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  b16c_next
	ADDQ $8, BX
	JMP  b16c_v8
b16c_v4:
	CMPQ CX, $4
	JB   b16c_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  b16c_next
	ADDQ $4, BX
	SUBQ $4, CX
b16c_v2:
	CMPQ CX, $2
	JB   b16c_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  b16c_next
	ADDQ $2, BX
	SUBQ $2, CX
b16c_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  b16c_next
	JMP  found
b16c_next:
	TESTQ R11, R11
	JNZ  b16c_cand
	JMP  b16_next
b16_next:
	ADDQ $16, DI
	LEAQ 16(DI), R15
	CMPQ R15, DX
	JBE  b16_loop
	CMPQ DI, DX
	JAE  not_found
	MOVQ DX, DI
	SUBQ $16, DI
	LEAQ (SI)(DI*1), R9
	MOVOU -1(R9)(R13*1), X3
	PCMPEQB X1, X3
	MOVOU 1(R9), X5
	PCMPEQB X4, X5
	PAND X5, X3
	MOVOU (R9), X2
	PCMPEQB X0, X2
	PAND X2, X3
	PMOVMSKB X3, R11
	TESTL R11, R11
	JZ   not_found
b16t_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
b16t_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   b16t_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  b16t_next
	ADDQ $8, BX
	JMP  b16t_v8
b16t_v4:
	CMPQ CX, $4
	JB   b16t_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  b16t_next
	ADDQ $4, BX
	SUBQ $4, CX
b16t_v2:
	CMPQ CX, $2
	JB   b16t_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  b16t_next
	ADDQ $2, BX
	SUBQ $2, CX
b16t_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  b16t_next
	JMP  found
b16t_next:
	TESTQ R11, R11
	JNZ  b16t_cand
	JMP  not_found
scalar_start:
	XORQ DI, DI
st_loop:
	CMPQ DI, DX
	JAE  not_found
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
st_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   st_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  st_next
	ADDQ $8, BX
	JMP  st_v8
st_v4:
	CMPQ CX, $4
	JB   st_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  st_next
	ADDQ $4, BX
	SUBQ $4, CX
st_v2:
	CMPQ CX, $2
	JB   st_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  st_next
	ADDQ $2, BX
	SUBQ $2, CX
st_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  st_next
	JMP  found
st_next:
	INCQ DI
	CMPQ DI, DX
	JB   st_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	VZEROUPPER
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	VZEROUPPER
	RET

// func indexSmallAVX512(s, sep []byte) int
TEXT ·indexSmallAVX512(SB), NOSPLIT, $0-56
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), DX
	MOVQ sep_base+24(FP), R8
	MOVQ sep_len+32(FP), R13
	CMPQ R13, $2
	JB   not_found
	CMPQ R13, DX
	JA   not_found
	SUBQ R13, DX
	INCQ DX
	XORQ BX, BX
	MOVB (R8), BL
	MOVD BX, X0
	VPBROADCASTB X0, Z0
	XORQ BX, BX
	MOVB 1(R8), BL
	MOVD BX, X4
	VPBROADCASTB X4, Z4
	XORQ BX, BX
	MOVB -1(R8)(R13*1), BL
	MOVD BX, X1
	VPBROADCASTB X1, Z1
	MOVQ $-1, AX
	KMOVQ AX, K7
	MOVQ DX, R15
	ADDQ R13, R15
	DECQ R15
	CMPQ R15, $64
	JBE  small64
	CMPQ DX, $64
	JB   scalar_start
	XORQ DI, DI
avx512_loop:
	LEAQ (SI)(DI*1), R9
	VPCMPEQB -1(R9)(R13*1), Z1, K7, K1
	VPCMPEQB 1(R9), Z4, K1, K2
	VPCMPEQB (R9), Z0, K2, K0
	KMOVQ K0, R11
	TESTQ R11, R11
	JZ   avx512_next
avx512_b_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
avx512_b_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   avx512_b_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  avx512_b_next
	ADDQ $8, BX
	JMP  avx512_b_v8
avx512_b_v4:
	CMPQ CX, $4
	JB   avx512_b_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  avx512_b_next
	ADDQ $4, BX
	SUBQ $4, CX
avx512_b_v2:
	CMPQ CX, $2
	JB   avx512_b_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  avx512_b_next
	ADDQ $2, BX
	SUBQ $2, CX
avx512_b_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  avx512_b_next
	JMP  found
avx512_b_next:
	TESTQ R11, R11
	JNZ  avx512_b_cand
	JMP  avx512_next
avx512_next:
	ADDQ $64, DI
	LEAQ 64(DI), R15
	CMPQ R15, DX
	JBE  avx512_loop
	CMPQ DI, DX
	JAE  not_found
	MOVQ DX, DI
	SUBQ $64, DI
	LEAQ (SI)(DI*1), R9
	VPCMPEQB -1(R9)(R13*1), Z1, K7, K1
	VPCMPEQB 1(R9), Z4, K1, K2
	VPCMPEQB (R9), Z0, K2, K0
	KMOVQ K0, R11
	TESTQ R11, R11
	JZ   not_found
avx512_t_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
avx512_t_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   avx512_t_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  avx512_t_next
	ADDQ $8, BX
	JMP  avx512_t_v8
avx512_t_v4:
	CMPQ CX, $4
	JB   avx512_t_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  avx512_t_next
	ADDQ $4, BX
	SUBQ $4, CX
avx512_t_v2:
	CMPQ CX, $2
	JB   avx512_t_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  avx512_t_next
	ADDQ $2, BX
	SUBQ $2, CX
avx512_t_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  avx512_t_next
	JMP  found
avx512_t_next:
	TESTQ R11, R11
	JNZ  avx512_t_cand
	JMP  not_found
small64:
	CMPQ R15, $64
	JE   sm_full
	MOVQ R15, CX
	MOVQ $1, AX
	SHLQ CL, AX
	DECQ AX
	KMOVQ AX, K1
	VMOVDQU8 (SI), K1, Z2
	JMP  sm_loaded
sm_full:
	VMOVDQU64 (SI), Z2
sm_loaded:
	VPCMPEQB Z0, Z2, K7, K1
	VPCMPEQB Z4, Z2, K7, K2
	VPCMPEQB Z1, Z2, K7, K3
	KMOVQ K1, R11
	KMOVQ K2, R12
	SHRQ $1, R12
	ANDQ R12, R11
	KMOVQ K3, R12
	MOVQ R13, CX
	DECQ CX
	SHRQ CL, R12
	ANDQ R12, R11
	MOVQ $1, AX
	MOVQ DX, CX
	SHLQ CL, AX
	DECQ AX
	ANDQ AX, R11
	TESTQ R11, R11
	JZ   not_found
	XORQ DI, DI
sm_cand:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
sm_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   sm_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  sm_next
	ADDQ $8, BX
	JMP  sm_v8
sm_v4:
	CMPQ CX, $4
	JB   sm_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  sm_next
	ADDQ $4, BX
	SUBQ $4, CX
sm_v2:
	CMPQ CX, $2
	JB   sm_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  sm_next
	ADDQ $2, BX
	SUBQ $2, CX
sm_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  sm_next
	JMP  found
sm_next:
	TESTQ R11, R11
	JNZ  sm_cand
	JMP  not_found
scalar_start:
	XORQ DI, DI
st_loop:
	CMPQ DI, DX
	JAE  not_found
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  st_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	MOVQ $1, BX
	LEAQ -1(R13), R15
st_v8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   st_v4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  st_next
	ADDQ $8, BX
	JMP  st_v8
st_v4:
	CMPQ CX, $4
	JB   st_v2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  st_next
	ADDQ $4, BX
	SUBQ $4, CX
st_v2:
	CMPQ CX, $2
	JB   st_v1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  st_next
	ADDQ $2, BX
	SUBQ $2, CX
st_v1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  st_next
	JMP  found
st_next:
	INCQ DI
	CMPQ DI, DX
	JB   st_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	VZEROUPPER
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	VZEROUPPER
	RET

