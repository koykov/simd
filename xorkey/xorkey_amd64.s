#include "textflag.h"

// func encode32AVX2(data []byte, key []byte)
// key must be exactly 32 bytes long
TEXT ·encode32AVX2(SB), NOSPLIT, $0-48
        MOVQ    data_base+0(FP), AX
        MOVQ    data_len+8(FP), CX
        MOVQ    key_base+24(FP), DX
        VMOVDQU (DX), Y0

main_loop:
        CMPQ    CX, $0x40
        JL      tail_start
        VPXOR   (AX), Y0, Y1
        VMOVDQU Y1, (AX)
        VPXOR   32(AX), Y0, Y1
        VMOVDQU Y1, 32(AX)
        ADDQ    $0x40, AX
        SUBQ    $0x40, CX
        JMP     main_loop

tail_start:
        XORQ BX, BX

tail_loop:
        CMPQ CX, $0x00
        JE   done
        MOVB (DX)(BX*1), SI
        XORB (AX), SI
        MOVB SI, (AX)
        INCQ AX
        DECQ CX
        INCQ BX
        CMPQ BX, $0x20
        JE   reset_index
        JMP  tail_loop

reset_index:
        SUBQ $0x20, BX
        JMP  tail_loop

done:
        RET

// func encode64AVX2(data []byte, key []byte)
// key must be exactly 64 bytes long
TEXT ·encode64AVX2(SB), NOSPLIT, $0-48
        MOVQ    data_base+0(FP), AX
        MOVQ    data_len+8(FP), CX
        MOVQ    key_base+24(FP), DX

        VMOVDQU (DX), Y0
        VMOVDQU 32(DX), Y1

main_loop:
        CMPQ    CX, $0x80
        JL      tail_start

        VPXOR   (AX), Y0, Y2
        VMOVDQU Y2, (AX)
        VPXOR   32(AX), Y1, Y2
        VMOVDQU Y2, 32(AX)

        VPXOR   64(AX), Y0, Y2
        VMOVDQU Y2, 64(AX)
        VPXOR   96(AX), Y1, Y2
        VMOVDQU Y2, 96(AX)

        ADDQ    $0x80, AX
        SUBQ    $0x80, CX
        JMP     main_loop

tail_start:
        XORQ BX, BX

tail_loop:
        CMPQ CX, $0x00
        JE   done
        MOVB (DX)(BX*1), SI
        XORB (AX), SI
        MOVB SI, (AX)
        INCQ AX
        DECQ CX
        INCQ BX
        CMPQ BX, $0x40
        JE   reset_index
        JMP  tail_loop

reset_index:
        SUBQ $0x40, BX
        JMP  tail_loop

done:
        RET

// func encode32AVX512(data []byte, key []byte)
// key must be exactly 32 bytes long
TEXT ·encode32AVX512(SB), NOSPLIT, $0-48
        MOVQ    data_base+0(FP), AX
        MOVQ    data_len+8(FP), CX
        MOVQ    key_base+24(FP), DX
        VBROADCASTI64X4 (DX), Z0   // key32 || key32

main_loop:
        CMPQ    CX, $0x100
        JL      loop64

        VPXORQ  (AX), Z0, Z1
        VMOVDQU64 Z1, (AX)
        VPXORQ  64(AX), Z0, Z1
        VMOVDQU64 Z1, 64(AX)
        VPXORQ  128(AX), Z0, Z1
        VMOVDQU64 Z1, 128(AX)
        VPXORQ  192(AX), Z0, Z1
        VMOVDQU64 Z1, 192(AX)

        ADDQ    $0x100, AX
        SUBQ    $0x100, CX
        JMP     main_loop

loop64:
        CMPQ    CX, $0x40
        JL      tail_start

        VPXORQ  (AX), Z0, Z1
        VMOVDQU64 Z1, (AX)

        ADDQ    $0x40, AX
        SUBQ    $0x40, CX
        JMP     loop64

tail_start:
        XORQ BX, BX

tail_loop:
        CMPQ CX, $0x00
        JE   done
        MOVB (DX)(BX*1), SI
        XORB (AX), SI
        MOVB SI, (AX)
        INCQ AX
        DECQ CX
        INCQ BX
        CMPQ BX, $0x20
        JE   reset_index
        JMP  tail_loop

reset_index:
        SUBQ $0x20, BX
        JMP  tail_loop

done:
        VZEROUPPER
        RET

// func encode64AVX512(data []byte, key []byte)
// key must be exactly 64 bytes long
TEXT ·encode64AVX512(SB), NOSPLIT, $0-48
        MOVQ    data_base+0(FP), AX
        MOVQ    data_len+8(FP), CX
        MOVQ    key_base+24(FP), DX

        VMOVDQU64 (DX), Z0

main_loop:
        CMPQ    CX, $0x100
        JL      loop64

        VPXORQ  (AX), Z0, Z1
        VMOVDQU64 Z1, (AX)
        VPXORQ  64(AX), Z0, Z1
        VMOVDQU64 Z1, 64(AX)
        VPXORQ  128(AX), Z0, Z1
        VMOVDQU64 Z1, 128(AX)
        VPXORQ  192(AX), Z0, Z1
        VMOVDQU64 Z1, 192(AX)

        ADDQ    $0x100, AX
        SUBQ    $0x100, CX
        JMP     main_loop

loop64:
        CMPQ    CX, $0x40
        JL      tail_start

        VPXORQ  (AX), Z0, Z1
        VMOVDQU64 Z1, (AX)

        ADDQ    $0x40, AX
        SUBQ    $0x40, CX
        JMP     loop64

tail_start:
        XORQ BX, BX

tail_loop:
        CMPQ CX, $0x00
        JE   done
        MOVB (DX)(BX*1), SI
        XORB (AX), SI
        MOVB SI, (AX)
        INCQ AX
        DECQ CX
        INCQ BX
        CMPQ BX, $0x40
        JE   reset_index
        JMP  tail_loop

reset_index:
        SUBQ $0x40, BX
        JMP  tail_loop

done:
        VZEROUPPER
        RET
