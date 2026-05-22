//
// rdrand_amd64.s
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// Distributed under terms of the MIT license.
//

#include "textflag.h"

// func rdrand64() (val uint64, ok bool)
TEXT ·rdrand64(SB), NOSPLIT, $0-9
    BYTE $0x48; BYTE $0x0f; BYTE $0xc7; BYTE $0xf0 // RDRAND RAX
    JCC fail
    MOVQ AX, val+0(FP)
    MOVB $1, ok+8(FP)
    RET
fail:
    MOVQ $0, val+0(FP)
    MOVB $0, ok+8(FP)
    RET
