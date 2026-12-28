#include "textflag.h"

// func indexSSE2(s, sep []byte) int
TEXT ·indexSSE2(SB), NOSPLIT, $0-56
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
	XORQ DI, DI
	CMPQ DX, $16
	JB   tail
block_loop:
	LEAQ (SI)(DI*1), R9
	MOVOU (R9), X2
	PCMPEQB X0, X2
	PMOVMSKB X2, R11
	TESTL R11, R11
	JZ   next_block
	MOVOU 1(R9), X2
	PCMPEQB X4, X2
	PMOVMSKB X2, R12
	ANDL R12, R11
	JZ   next_block
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVOU (R10), X2
	PCMPEQB X1, X2
	PMOVMSKB X2, R12
	ANDL R12, R11
	JZ   next_block
cand_loop:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	CMPQ R13, $2
	JE   found
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   blong
	CMPQ R13, $3
	JE   b3
	CMPQ R13, $4
	JE   b4
	CMPQ R13, $6
	JBE  b56
	CMPQ R13, $7
	JE   b7
	CMPQ R13, $8
	JE   b8
	CMPQ R13, $9
	JE   b9
	CMPQ R13, $10
	JE   b10
	CMPQ R13, $11
	JE   b11
b12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	JMP  found
b9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	JMP  found
b4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
blong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
bl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   bl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  next_candidate
	ADDQ $8, BX
	JMP  bl8
bl4:
	CMPQ CX, $4
	JB   bl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  next_candidate
	ADDQ $4, BX
	SUBQ $4, CX
bl2:
	CMPQ CX, $2
	JB   bl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  next_candidate
	ADDQ $2, BX
	SUBQ $2, CX
bl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
next_candidate:
	TESTQ R11, R11
	JNZ  cand_loop
next_block:
	ADDQ $16, DI
	LEAQ 16(DI), R15
	CMPQ R15, DX
	JBE  block_loop
tail:
	CMPQ DI, DX
	JAE  not_found
tail_loop:
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   tlong
	CMPQ R13, $3
	JE   t3
	CMPQ R13, $4
	JE   t4
	CMPQ R13, $6
	JBE  t56
	CMPQ R13, $7
	JE   t7
	CMPQ R13, $8
	JE   t8
	CMPQ R13, $9
	JE   t9
	CMPQ R13, $10
	JE   t10
	CMPQ R13, $11
	JE   t11
t12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	JMP  found
t9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	JMP  found
t4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tlong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
tl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   tl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  tail_next
	ADDQ $8, BX
	JMP  tl8
tl4:
	CMPQ CX, $4
	JB   tl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  tail_next
	ADDQ $4, BX
	SUBQ $4, CX
tl2:
	CMPQ CX, $2
	JB   tl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  tail_next
	ADDQ $2, BX
	SUBQ $2, CX
tl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tail_next:
	INCQ DI
	CMPQ DI, DX
	JB   tail_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	RET

// func indexAVX2(s, sep []byte) int
TEXT ·indexAVX2(SB), NOSPLIT, $0-56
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
	VPBROADCASTB X4, Y6
	XORQ BX, BX
	MOVB -1(R8)(R13*1), BL
	MOVD BX, X1
	VPBROADCASTB X1, Y1
	XORQ DI, DI
	CMPQ DX, $32
	JB   tail
block_loop:
	LEAQ (SI)(DI*1), R9
	VMOVDQU (R9), Y2
	VPCMPEQB Y0, Y2, Y3
	VPMOVMSKB Y3, R11
	TESTL R11, R11
	JZ   next_block
	VMOVDQU 1(R9), Y2
	VPCMPEQB Y6, Y2, Y3
	VPMOVMSKB Y3, R12
	ANDL R12, R11
	JZ   next_block
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	VMOVDQU (R10), Y2
	VPCMPEQB Y1, Y2, Y3
	VPMOVMSKB Y3, R12
	ANDL R12, R11
	JZ   next_block
cand_loop:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	CMPQ R13, $2
	JE   found
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   blong
	CMPQ R13, $3
	JE   b3
	CMPQ R13, $4
	JE   b4
	CMPQ R13, $6
	JBE  b56
	CMPQ R13, $7
	JE   b7
	CMPQ R13, $8
	JE   b8
	CMPQ R13, $9
	JE   b9
	CMPQ R13, $10
	JE   b10
	CMPQ R13, $11
	JE   b11
b12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	JMP  found
b9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	JMP  found
b4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
blong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
bl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   bl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  next_candidate
	ADDQ $8, BX
	JMP  bl8
bl4:
	CMPQ CX, $4
	JB   bl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  next_candidate
	ADDQ $4, BX
	SUBQ $4, CX
bl2:
	CMPQ CX, $2
	JB   bl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  next_candidate
	ADDQ $2, BX
	SUBQ $2, CX
bl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
next_candidate:
	TESTQ R11, R11
	JNZ  cand_loop
next_block:
	ADDQ $32, DI
	LEAQ 32(DI), R15
	CMPQ R15, DX
	JBE  block_loop
tail:
	CMPQ DI, DX
	JAE  not_found
tail_loop:
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   tlong
	CMPQ R13, $3
	JE   t3
	CMPQ R13, $4
	JE   t4
	CMPQ R13, $6
	JBE  t56
	CMPQ R13, $7
	JE   t7
	CMPQ R13, $8
	JE   t8
	CMPQ R13, $9
	JE   t9
	CMPQ R13, $10
	JE   t10
	CMPQ R13, $11
	JE   t11
t12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	JMP  found
t9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	JMP  found
t4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tlong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
tl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   tl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  tail_next
	ADDQ $8, BX
	JMP  tl8
tl4:
	CMPQ CX, $4
	JB   tl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  tail_next
	ADDQ $4, BX
	SUBQ $4, CX
tl2:
	CMPQ CX, $2
	JB   tl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  tail_next
	ADDQ $2, BX
	SUBQ $2, CX
tl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tail_next:
	INCQ DI
	CMPQ DI, DX
	JB   tail_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	VZEROUPPER
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	VZEROUPPER
	RET

// func indexAVX512(s, sep []byte) int
TEXT ·indexAVX512(SB), NOSPLIT, $0-56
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
	XORQ DI, DI
	CMPQ DX, $64
	JB   tail
block_loop:
	LEAQ (SI)(DI*1), R9
	VPCMPEQB -1(R9)(R13*1), Z1, K7, K1
	VPCMPEQB 1(R9), Z4, K1, K2
	VPCMPEQB (R9), Z0, K2, K0
	KMOVQ K0, R11
	TESTQ R11, R11
	JZ   next_block
cand_loop:
	BSFQ R11, R12
	LEAQ -1(R11), R15
	ANDQ R15, R11
	MOVQ DI, R10
	ADDQ R12, R10
	CMPQ R13, $2
	JE   found
	LEAQ (SI)(R10*1), R9
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   blong
	CMPQ R13, $3
	JE   b3
	CMPQ R13, $4
	JE   b4
	CMPQ R13, $6
	JBE  b56
	CMPQ R13, $7
	JE   b7
	CMPQ R13, $8
	JE   b8
	CMPQ R13, $9
	JE   b9
	CMPQ R13, $10
	JE   b10
	CMPQ R13, $11
	JE   b11
b12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  next_candidate
	JMP  found
b9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
b56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  next_candidate
	JMP  found
b4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  next_candidate
	JMP  found
b3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
blong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
bl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   bl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  next_candidate
	ADDQ $8, BX
	JMP  bl8
bl4:
	CMPQ CX, $4
	JB   bl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  next_candidate
	ADDQ $4, BX
	SUBQ $4, CX
bl2:
	CMPQ CX, $2
	JB   bl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  next_candidate
	ADDQ $2, BX
	SUBQ $2, CX
bl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  next_candidate
	JMP  found
next_candidate:
	TESTQ R11, R11
	JNZ  cand_loop
next_block:
	ADDQ $64, DI
	LEAQ 64(DI), R15
	CMPQ R15, DX
	JBE  block_loop
tail:
	CMPQ DI, DX
	JAE  not_found
tail_loop:
	LEAQ (SI)(DI*1), R9
	MOVB (R9), AL
	MOVB (R8), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ R9, R10
	ADDQ R13, R10
	DECQ R10
	MOVB (R10), AL
	MOVB -1(R8)(R13*1), CL
	CMPB AL, CL
	JNE  tail_next
	MOVQ DI, R10
	CMPQ R13, $2
	JE   found
	CMPQ R13, $2
	JE   found
	CMPQ R13, $12
	JA   tlong
	CMPQ R13, $3
	JE   t3
	CMPQ R13, $4
	JE   t4
	CMPQ R13, $6
	JBE  t56
	CMPQ R13, $7
	JE   t7
	CMPQ R13, $8
	JE   t8
	CMPQ R13, $9
	JE   t9
	CMPQ R13, $10
	JE   t10
	CMPQ R13, $11
	JE   t11
t12:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVW 9(R9), AX
	MOVW 9(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t11:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	MOVB 9(R9), AL
	MOVB 9(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t10:
	MOVQ 1(R9), AX
	MOVQ 1(R8), R12
	CMPQ AX, R12
	JNE  tail_next
	JMP  found
t9:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	MOVB 7(R9), AL
	MOVB 7(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t8:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVW 5(R9), AX
	MOVW 5(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t7:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	MOVB 5(R9), AL
	MOVB 5(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
t56:
	MOVL 1(R9), AX
	MOVL 1(R8), R12
	CMPL AX, R12
	JNE  tail_next
	JMP  found
t4:
	MOVW 1(R9), AX
	MOVW 1(R8), R12
	CMPW AX, R12
	JNE  tail_next
	JMP  found
t3:
	MOVB 1(R9), AL
	MOVB 1(R8), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tlong:
	MOVQ $1, BX
	LEAQ -1(R13), R15
tl8:
	MOVQ R15, CX
	SUBQ BX, CX
	CMPQ CX, $8
	JB   tl4
	MOVQ (R9)(BX*1), AX
	MOVQ (R8)(BX*1), R12
	CMPQ AX, R12
	JNE  tail_next
	ADDQ $8, BX
	JMP  tl8
tl4:
	CMPQ CX, $4
	JB   tl2
	MOVL (R9)(BX*1), AX
	MOVL (R8)(BX*1), R12
	CMPL AX, R12
	JNE  tail_next
	ADDQ $4, BX
	SUBQ $4, CX
tl2:
	CMPQ CX, $2
	JB   tl1
	MOVW (R9)(BX*1), AX
	MOVW (R8)(BX*1), R12
	CMPW AX, R12
	JNE  tail_next
	ADDQ $2, BX
	SUBQ $2, CX
tl1:
	TESTQ CX, CX
	JZ   found
	MOVB (R9)(BX*1), AL
	MOVB (R8)(BX*1), CL
	CMPB AL, CL
	JNE  tail_next
	JMP  found
tail_next:
	INCQ DI
	CMPQ DI, DX
	JB   tail_loop
	JMP  not_found
found:
	MOVQ R10, ret+48(FP)
	VZEROUPPER
	RET
not_found:
	MOVQ $-1, ret+48(FP)
	VZEROUPPER
	RET

