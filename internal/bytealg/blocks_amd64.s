//go:build !purego

#include "textflag.h"

// Reduce eight 32-byte comparisons to a single mask. One short final
// block can safely overlap the preceding one, including unaligned input.
TEXT ·equalBlocks(SB), NOSPLIT, $0-33
	MOVQ s_base+0(FP), SI
	MOVQ p_base+16(FP), DI
	MOVQ s_len+8(FP), DX
	PCALIGN $32
loop:
	VMOVDQU 0(SI), Y0
	VMOVDQU 32(SI), Y1
	VMOVDQU 64(SI), Y2
	VMOVDQU 96(SI), Y3
	VPCMPEQB 0(DI), Y0, Y0
	VPCMPEQB 32(DI), Y1, Y1
	VPCMPEQB 64(DI), Y2, Y2
	VPCMPEQB 96(DI), Y3, Y3
	VMOVDQU 128(SI), Y4
	VMOVDQU 160(SI), Y5
	VMOVDQU 192(SI), Y6
	VMOVDQU 224(SI), Y7
	VPCMPEQB 128(DI), Y4, Y4
	VPCMPEQB 160(DI), Y5, Y5
	VPCMPEQB 192(DI), Y6, Y6
	VPCMPEQB 224(DI), Y7, Y7
	VPAND Y0, Y1, Y0
	VPAND Y2, Y3, Y2
	VPAND Y4, Y5, Y4
	VPAND Y6, Y7, Y6
	VPAND Y0, Y2, Y0
	VPAND Y4, Y6, Y4
	VPAND Y0, Y4, Y0
	VPMOVMSKB Y0, AX
	CMPL AX, $-1
	JNE different
	ADDQ $256, SI
	ADDQ $256, DI
	SUBQ $256, DX
	CMPQ DX, $256
	JAE loop
	TESTQ DX, DX
	JZ equal
	LEAQ -256(SI)(DX*1), SI
	LEAQ -256(DI)(DX*1), DI
	MOVQ $256, DX
	JMP loop
different:
	VZEROUPPER
	MOVB $0, ret+32(FP)
	RET
equal:
	VZEROUPPER
	MOVB $1, ret+32(FP)
	RET
