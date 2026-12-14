#include "textflag.h"

// func request(args *[6]uint64) uint64
//
// A Valgrind client request: the special preamble (rolq $3, $13, $61, $51 of rdi) and xchgq rbx,rbx, with rax
// pointing at the arguments and rdx holding the default result (valgrind.h, amd64-linux). Natively the four
// rotations turn rdi a full 128 bits and the exchange does nothing: the call is a no-op.
TEXT ·request(SB), NOSPLIT, $0-16
	MOVQ args+0(FP), AX
	MOVQ $0, DX
	BYTE $0x48; BYTE $0xc1; BYTE $0xc7; BYTE $0x03
	BYTE $0x48; BYTE $0xc1; BYTE $0xc7; BYTE $0x0d
	BYTE $0x48; BYTE $0xc1; BYTE $0xc7; BYTE $0x3d
	BYTE $0x48; BYTE $0xc1; BYTE $0xc7; BYTE $0x33
	BYTE $0x48; BYTE $0x87; BYTE $0xdb
	MOVQ DX, ret+8(FP)
	RET
