//
// simd_amd64.s
// Copyright (C) 2026 Morten Houmøller Nygaard <mortzdk@gmail.com>
//
// AVX2 implementations for bit manipulation operations (popcount, zero-skip).
//
// Distributed under terms of the MIT license.
//

#include "textflag.h"

// LUT for bit counts of 4-bit nibbles
// Index i (0-15) contains the number of set bits in i.
DATA ·popcount_lut+0x00(SB)/8, $0x0302020102010100
DATA ·popcount_lut+0x08(SB)/8, $0x0403030203020201
GLOBL ·popcount_lut(SB), RODATA, $16

// Mask for nibble selection (0x0F)
DATA ·popcount_mask+0x00(SB)/8, $0x0F0F0F0F0F0F0F0F
DATA ·popcount_mask+0x08(SB)/8, $0x0F0F0F0F0F0F0F0F
GLOBL ·popcount_mask(SB), RODATA, $16

// func popcountAVX2(data []uint64) uint64
TEXT ·popcountAVX2(SB), NOSPLIT, $0-32
    MOVQ data_base+0(FP), SI
    MOVQ data_len+8(FP), CX
    
    // Load constants
    VBROADCASTI128 ·popcount_lut(SB), Y0
    VBROADCASTI128 ·popcount_mask(SB), Y1
    
    VPXOR Y3, Y3, Y3 // total count accumulator (4x 64-bit lanes)
    VPXOR Y7, Y7, Y7 // zero for SADBW

loop_pop:
    CMPQ CX, $0
    JE   done_pop

    VMOVDQU (SI), Y4 // Load 32 bytes
    
    // Low nibbles
    VPAND Y4, Y1, Y5    
    VPSHUFB Y5, Y0, Y5  
    
    // High nibbles
    VPSRLW $4, Y4, Y6   
    VPAND Y6, Y1, Y6    
    VPSHUFB Y6, Y0, Y6  
    
    VPADDB Y5, Y6, Y5   // Count per byte (max 8)
    
    // Sum counts in the 32 bytes into 64-bit lanes
    VPSADBW Y7, Y5, Y8
    VPADDQ Y8, Y3, Y3

    ADDQ $32, SI
    SUBQ $4, CX
    JMP loop_pop

done_pop:
    // Vertical sum of the 4x 64-bit lanes in Y3
    VEXTRACTI128 $1, Y3, X4 
    VPADDQ X4, X3, X3        
    
    // Horizontal sum of the 2x 64-bit lanes in X3
    VMOVQ X3, AX
    VPEXTRQ $1, X3, BX
    ADDQ BX, AX
    
    MOVQ AX, ret+24(FP)
    VZEROUPPER
    RET

// func skipZerosAVX2(data []uint64) int
TEXT ·skipZerosAVX2(SB), NOSPLIT, $0-32
    MOVQ data_base+0(FP), SI
    MOVQ data_len+8(FP), CX
    MOVQ $0, AX // offset in uint64s
    
    VPXOR Y0, Y0, Y0 // Zero register

loop_skip:
    CMPQ CX, AX
    JE   done_skip
    
    VMOVDQU (SI), Y1
    VPTEST Y1, Y1   // Test if all bits are zero
    JNZ  found_skip // Not zero, find where
    
    ADDQ $32, SI
    ADDQ $4, AX
    JMP  loop_skip

found_skip:
    // One of the 4 uint64s in the current block is non-zero
    // Check one by one to keep it simple and correct
    MOVQ 0(SI), DX
    TESTQ DX, DX
    JNZ done_skip
    INCQ AX
    
    MOVQ 8(SI), DX
    TESTQ DX, DX
    JNZ done_skip
    INCQ AX
    
    MOVQ 16(SI), DX
    TESTQ DX, DX
    JNZ done_skip
    INCQ AX
    
    // Must be the last one
    JMP done_skip

done_skip:
    MOVQ AX, ret+24(FP)
    VZEROUPPER
    RET

// func skipZerosReverseAVX2(data []uint64) int
TEXT ·skipZerosReverseAVX2(SB), NOSPLIT, $0-32
    MOVQ data_base+0(FP), SI
    MOVQ data_len+8(FP), CX
    
    // SI points to start, but we go from the end of data (which is CX uint64s long)
    LEAQ (SI)(CX*8), SI
    MOVQ $0, AX // count of zero uint64s

loop_rev:
    CMPQ CX, $0
    JE   done_rev
    
    SUBQ $32, SI
    VMOVDQU (SI), Y1
    VPTEST Y1, Y1
    JNZ  found_rev
    
    ADDQ $4, AX
    SUBQ $4, CX
    JMP  loop_rev

found_rev:
    // Check from the end of this 4-word block
    MOVQ 24(SI), DX
    TESTQ DX, DX
    JNZ done_rev
    INCQ AX
    
    MOVQ 16(SI), DX
    TESTQ DX, DX
    JNZ done_rev
    INCQ AX
    
    MOVQ 8(SI), DX
    TESTQ DX, DX
    JNZ done_rev
    INCQ AX
    
    // Must be the first one in the block
    INCQ AX
    JMP done_rev

done_rev:
    MOVQ AX, ret+24(FP)
    VZEROUPPER
    RET
