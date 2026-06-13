//go:build arm64

#include "textflag.h"
// func NumTrailingZeros(x uint64) int
TEXT ·NumTrailingZeros(SB), NOSPLIT|NOFRAME, $0-16
	MOVD x+0(FP), R0
	MOVD $5, R1
	MOVD $0, R2
start:
	UDIV R1, R0, R0
	CBZ R0, finish
	ADD R0, R2
	B start
finish:
	MOVD R2, ret+8(FP)
	RET
