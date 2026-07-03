//go:build arm64

#include "textflag.h"
// func NumTrailingZeros_NaiveAssembly(x uint64) int
TEXT ·NumTrailingZeros_NaiveAssembly(SB), NOSPLIT|NOFRAME, $0-16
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


// func NumTrailingZeros_SmartAssembly(x uint64) int
TEXT ·NumTrailingZeros_SmartAssembly(SB), NOSPLIT|NOFRAME, $0-16
	MOVD x+0(FP), R0
    MOVD ZR, R1                     
    MOVD $-3689348814741910324, R3 
    MOVK $52429, R3                 
    JMP cond
start:                     
    UMULH R3, R0, R2                
    LSR $2, R2, R0                  
    ADD R2>>2, R1, R1   
cond:            
    CBNZ R0, start              
    MOVD R1, ret+8(FP)                     
    RET     
