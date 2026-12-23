//go:build !purego

#include "textflag.h"

// Two overlapping vectors cover all legal starts. Build one bit per start
// from matching two anchors. Even the last load ends inside text.
TEXT ·shortAVX2(SB), NOSPLIT, $0-48
	MOVQ text_base+0(FP), DI
	MOVQ text_len+8(FP), CX
	MOVQ needle_base+16(FP), SI
	MOVQ needle_len+24(FP), R8
	VPBROADCASTB (SI), Y0
	MOVQ gap+32(FP), R9
	VPBROADCASTB (SI)(R9*1), Y1
	ADDQ DI, R9
	SUBQ R8, CX
	CMPQ CX, $31
	JB narrow
	VPCMPEQB (DI), Y0, Y2
	VPCMPEQB (R9), Y1, Y3
	VPCMPEQB -31(DI)(CX*1), Y0, Y4
	VPCMPEQB -31(R9)(CX*1), Y1, Y5
	VPAND Y2, Y3, Y2
	VPAND Y4, Y5, Y4
	VPMOVMSKB Y2, AX
	VPMOVMSKB Y4, DX
	SUBQ $31, CX
	JMP merge
narrow:
	CMPQ CX, $15
	JB small
	VPCMPEQB (DI), X0, X2
	VPCMPEQB (R9), X1, X3
	VPCMPEQB -15(DI)(CX*1), X0, X4
	VPCMPEQB -15(R9)(CX*1), X1, X5
	VPAND X2, X3, X2
	VPAND X4, X5, X4
	VPMOVMSKB X2, AX
	VPMOVMSKB X4, DX
	SUBQ $15, CX
	JMP merge
small:
	// Load just eight bytes, discarding the upper lanes even if both
	// anchors are NUL and compare equal to the zero-filled part.
	VMOVQ (DI), X2
	VMOVQ (R9), X3
	VMOVQ -7(DI)(CX*1), X4
	VMOVQ -7(R9)(CX*1), X5
	VPCMPEQB X2, X0, X2
	VPCMPEQB X3, X1, X3
	VPCMPEQB X4, X0, X4
	VPCMPEQB X5, X1, X5
	VPAND X2, X3, X2
	VPAND X4, X5, X4
	VPMOVMSKB X2, AX
	VPMOVMSKB X4, DX
	ANDL $255, AX
	ANDL $255, DX
	SUBQ $7, CX
merge:
	SHLQ CX, DX
	ORQ DX, AX
	JZ none
next:
	BSFQ AX, BX
	LEAQ (DI)(BX*1), DX
	CMPQ R8, $3
	JA wider
	CMPQ R8, $2
	JE done
	MOVW 1(SI), CX
	CMPW CX, 1(DX)
	JE done
again:
	LEAQ -1(AX), CX
	ANDQ CX, AX
	JNZ next
none:
	MOVQ $-1, BX
done:
	VZEROUPPER
	MOVQ BX, ret+40(FP)
	RET
wider:
	CMPQ R8, $8
	JA large
	MOVL (SI), CX
	CMPL CX, (DX)
	JNE again
	MOVL -4(SI)(R8*1), CX
	CMPL CX, -4(DX)(R8*1)
	JE done
	JMP again
large:
	CMPQ R8, $16
	JA wide
	MOVQ (SI), CX
	CMPQ CX, (DX)
	JNE again
	MOVQ -8(SI)(R8*1), CX
	CMPQ CX, -8(DX)(R8*1)
	JE done
	JMP again
wide:
	VMOVDQU (SI), X0
	VMOVDQU -16(SI)(R8*1), X1
	VPCMPEQB (DX), X0, X2
	VPCMPEQB -16(DX)(R8*1), X1, X3
	VPAND X2, X3, X2
	VPMOVMSKB X2, CX
	CMPL CX, $65535
	JE done
	JMP again
