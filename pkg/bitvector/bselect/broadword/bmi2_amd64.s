//
// bmi2_amd64.s
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// BMI2 implementation of select within a 64-bit word.
//
// Distributed under terms of the MIT license.
//

#include "textflag.h"

// func select64BMI2(word uint64, j uint64) uint64
TEXT ·select64BMI2(SB), NOSPLIT, $0-24
    MOVQ word+0(FP), DX // Mask
    MOVQ j+8(FP), CX
    
    // Compute 1 << (j-1)
    MOVQ $1, AX         // Source
    DECQ CX
    SHLQ CX, AX
    
    // PDEPQ mask, source, dest
    // Deposits bits from source to positions in dest where mask bits are set.
    // Bit 0 of source -> 1st set bit of mask
    // Bit 1 of source -> 2nd set bit of mask
    // ...
    // Bit j-1 of source -> j-th set bit of mask
    PDEPQ DX, AX, AX
    
    // TZCNT AX
    TZCNTQ AX, AX
    
    MOVQ AX, ret+16(FP)
    RET
