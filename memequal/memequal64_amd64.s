#include "textflag.h"

// func memequalSSE2(a []uint64, b []uint64) bool
TEXT ·memequalSSE2(SB), NOSPLIT, $0-49
    MOVQ a_len+8(FP), CX
    MOVQ a_base+0(FP), SI
    MOVQ b_base+24(FP), DI

    TESTQ CX, CX
    JZ     eq

    MOVQ CX, R8
    SHLQ $3, R8

    MOVQ R8, R9
    SHRQ $4, R9
    JZ    tail

    XORQ R10, R10

loop:
    MOVOU (SI)(R10*1), X0
    MOVOU (DI)(R10*1), X1
    PCMPEQB X0, X1
    PMOVMSKB X1, R11
    CMPL R11, $0xFFFF
    JNE  neq

    ADDQ $16, R10
    DECQ R9
    JNZ  loop

tail:
    MOVQ R8, R9
    ANDQ $15, R9
    JZ   eq

    MOVQ R8, R11
    SUBQ R9, R11

tail_8:
    CMPQ R9, $8
    JB   tail_4
    MOVQ (SI)(R11*1), R12
    MOVQ (DI)(R11*1), R13
    CMPQ R12, R13
    JNE  neq
    ADDQ $8, R11
    SUBQ $8, R9
    JMP  tail_8

tail_4:
    CMPQ R9, $4
    JB   tail_2
    MOVL (SI)(R11*1), R12
    MOVL (DI)(R11*1), R13
    CMPL R12, R13
    JNE  neq
    ADDQ $4, R11
    SUBQ $4, R9

tail_2:
    CMPQ R9, $2
    JB   tail_1
    MOVW (SI)(R11*1), R12
    MOVW (DI)(R11*1), R13
    CMPW R12, R13
    JNE  neq
    ADDQ $2, R11
    SUBQ $2, R9

tail_1:
    CMPQ R9, $1
    JB   eq
    MOVB (SI)(R11*1), R12
    MOVB (DI)(R11*1), R13
    CMPB R12, R13
    JNE  neq

eq:
    MOVB $1, ret+48(FP)
    RET

neq:
    MOVB $0, ret+48(FP)
    RET

// func memequalAVX2(a []uint64, b []uint64) bool
TEXT ·memequalAVX2(SB), NOSPLIT, $0-49
    MOVQ a_len+8(FP), CX
    MOVQ a_base+0(FP), SI
    MOVQ b_base+24(FP), DI

    TESTQ CX, CX
    JZ     eq

    MOVQ CX, R8
    SHLQ $3, R8

    MOVQ R8, R9
    SHRQ $5, R9
    XORQ R10, R10

    CMPQ R9, $0
    JE    handle_remainder

loop32:
    VMOVDQU (SI)(R10*1), Y0
    VMOVDQU (DI)(R10*1), Y1
    VPCMPEQB Y0, Y1, Y2
    VPMOVMSKB Y2, R11
    CMPL R11, $0xFFFFFFFF
    JNE  neq

    ADDQ $32, R10
    DECQ R9
    JNZ  loop32

handle_remainder:
    MOVQ R8, R9
    SUBQ R10, R9

    XORQ R11, R11

remainder_loop:
    CMPQ R11, R9
    JAE  eq

    MOVB (SI)(R10*1), R12
    MOVB (DI)(R10*1), R13
    CMPB R12, R13
    JNE  neq

    INCQ R10
    INCQ R11
    JMP  remainder_loop

eq:
    MOVB $1, ret+48(FP)
    VZEROUPPER
    RET

neq:
    MOVB $0, ret+48(FP)
    VZEROUPPER
    RET

// func memequalAVX512(a []uint64, b []uint64) bool
TEXT ·memequalAVX512(SB), NOSPLIT, $0-49
    MOVQ a_base+0(FP), SI
    MOVQ b_base+24(FP), DI
    MOVQ a_len+8(FP), CX

    TESTQ CX, CX
    JZ    eq

    MOVQ $0xFF, AX
    KMOVQ AX, K1

    // 4 zmm blocks (256 bytes) per iteration
loop256:
    CMPQ CX, $32
    JB   loop64

    VMOVDQU64 (SI), Z0
    VMOVDQU64 (DI), Z1
    VPCMPEQQ Z1, Z0, K1, K2
    KMOVQ K2, AX
    CMPQ AX, $0xFF
    JNE  not_equal

    VMOVDQU64 64(SI), Z2
    VMOVDQU64 64(DI), Z3
    VPCMPEQQ Z3, Z2, K1, K2
    KMOVQ K2, AX
    CMPQ AX, $0xFF
    JNE  not_equal

    VMOVDQU64 128(SI), Z4
    VMOVDQU64 128(DI), Z5
    VPCMPEQQ Z5, Z4, K1, K2
    KMOVQ K2, AX
    CMPQ AX, $0xFF
    JNE  not_equal

    VMOVDQU64 192(SI), Z6
    VMOVDQU64 192(DI), Z7
    VPCMPEQQ Z7, Z6, K1, K2
    KMOVQ K2, AX
    CMPQ AX, $0xFF
    JNE  not_equal

    ADDQ $256, SI
    ADDQ $256, DI
    SUBQ $32, CX
    JMP  loop256

loop64:
    CMPQ CX, $8
    JB   tail

    VMOVDQU64 (SI), Z0
    VMOVDQU64 (DI), Z1
    VPCMPEQQ Z1, Z0, K1, K2
    KMOVQ K2, AX
    CMPQ AX, $0xFF
    JNE  not_equal

    ADDQ $64, SI
    ADDQ $64, DI
    SUBQ $8, CX
    JMP  loop64

tail:
    TESTQ CX, CX
    JZ   eq

    MOVQ (SI), AX
    CMPQ (DI), AX
    JNE  not_equal

    ADDQ $8, SI
    ADDQ $8, DI
    DECQ CX
    JMP  tail

eq:
    MOVB $1, ret+48(FP)
    VZEROUPPER
    RET

not_equal:
    MOVB $0, ret+48(FP)
    VZEROUPPER
    RET
