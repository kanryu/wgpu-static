//go:build linux && amd64

#include "textflag.h"

// SysV passes callback-info aggregates larger than two eightbytes in memory.
// These entries are reached through purego.SyscallN so callbacks can re-enter Go.
TEXT ·requestABITrampoline(SB), NOSPLIT|NOFRAME, $0
	MOVQ 8(SP), R10
	MOVQ 16(SP), R11
	MOVQ DI, AX
	MOVQ SI, DI
	MOVQ DX, SI
	SUBQ $56, SP
	MOVQ CX, 0(SP)
	MOVQ R8, 8(SP)
	MOVQ R9, 16(SP)
	MOVQ R10, 24(SP)
	MOVQ R11, 32(SP)
	MOVQ AX, R11
	CALL R11
	ADDQ $56, SP
	RET

TEXT ·requestABITrampolinePtr(SB), NOSPLIT, $0-8
	LEAQ ·requestABITrampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET

// WGPUSurfaceCapabilities is a 64-byte memory-class argument on SysV amd64.
TEXT ·surfaceCapabilitiesTrampoline(SB), NOSPLIT|NOFRAME, $0
	MOVQ DI, R11
	MOVQ SI, AX
	SUBQ $72, SP
	MOVQ 0(AX), CX
	MOVQ CX, 0(SP)
	MOVQ 8(AX), CX
	MOVQ CX, 8(SP)
	MOVQ 16(AX), CX
	MOVQ CX, 16(SP)
	MOVQ 24(AX), CX
	MOVQ CX, 24(SP)
	MOVQ 32(AX), CX
	MOVQ CX, 32(SP)
	MOVQ 40(AX), CX
	MOVQ CX, 40(SP)
	MOVQ 48(AX), CX
	MOVQ CX, 48(SP)
	MOVQ 56(AX), CX
	MOVQ CX, 56(SP)
	CALL R11
	ADDQ $72, SP
	RET

TEXT ·surfaceCapabilitiesTrampolinePtr(SB), NOSPLIT, $0-8
	LEAQ ·surfaceCapabilitiesTrampoline(SB), AX
	MOVQ AX, ret+0(FP)
	RET
