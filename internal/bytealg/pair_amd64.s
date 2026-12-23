//go:build !purego

#include "textflag.h"

// Each mask bit is one possible start. Both loads stay within s, even
// when the last 32 positions overlap the preceding block.
TEXT ·pairAVX2(SB), NOSPLIT, $0-40
	MOVQ s_base+0(FP), SI
	MOVQ s_len+8(FP), DX
	MOVQ gap+16(FP), CX
	VPBROADCASTB a+24(FP), Y0
	VPBROADCASTB b+25(FP), Y1
	SUBQ CX, DX
	LEAQ -32(SI)(DX*1), DX  // final legal vector start
	MOVQ SI, DI
	LEAQ -32(DX), R8
	CMPQ DI, R8
	JA single

	// The prefix costs more than it saves on a handful of blocks.
	LEAQ 480(DI), AX  // 512 candidate starts minus the last vector
	CMPQ AX, DX
	JA pairloop

	// Align whichever stream requires less overlap after the prefix.
	// If either is already aligned there is no need for a prefix.
	MOVQ DI, R10
	LEAQ (DI)(CX*1), AX
	ANDQ $31, R10
	ANDQ $31, AX
	CMPQ R10, AX
	CMOVQHI AX, R10
	TESTQ R10, R10
	JZ pairloop
	VPCMPEQB (DI), Y0, Y2
	VPCMPEQB (DI)(CX*1), Y1, Y3
	VPAND Y2, Y3, Y2
	VPMOVMSKB Y2, AX
	TESTL AX, AX
	JNZ found
	ADDQ $32, DI
	SUBQ R10, DI
	CMPQ DI, R8
	JA single

	PCALIGN $32
pairloop:
	VPCMPEQB (DI), Y0, Y2
	VPCMPEQB (DI)(CX*1), Y1, Y3
	VPCMPEQB 32(DI), Y0, Y4
	VPCMPEQB 32(DI)(CX*1), Y1, Y5
	VPAND Y2, Y3, Y2
	VPAND Y4, Y5, Y4
	VPOR Y2, Y4, Y3
	VPMOVMSKB Y3, AX
	TESTL AX, AX
	JNZ pairhit
	ADDQ $64, DI
	CMPQ DI, R8
	JBE pairloop
	CMPQ DI, DX
	JA tail

single:
	VPCMPEQB (DI), Y0, Y2
	VPCMPEQB (DI)(CX*1), Y1, Y3
	VPAND Y2, Y3, Y2
	VPMOVMSKB Y2, AX
	TESTL AX, AX
	JNZ found
	CMPQ DI, DX
	JE miss
tail:
	MOVQ DX, DI
	JMP single
pairhit:
	VPMOVMSKB Y2, AX
	TESTL AX, AX
	JNZ found
	ADDQ $32, DI
	VPMOVMSKB Y4, AX
found:
	BSFL AX, AX
	SUBQ SI, DI
	ADDQ DI, AX
	VZEROUPPER
	MOVQ AX, ret+32(FP)
	RET
miss:
	VZEROUPPER
	MOVQ $-1, ret+32(FP)
	RET
