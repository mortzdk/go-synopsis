//go:build amd64 && !nosasm

// func clmul(a, b uint64) (lo, hi uint64)
TEXT ·clmul(SB), 4, $0-32
    MOVQ a+0(FP), X0    // Load 'a' into low 64 bits of X0
    MOVQ b+8(FP), X1    // Load 'b' into low 64 bits of X1
    PCLMULQDQ $0x00, X1, X0
    MOVQ X0, lo+16(FP)  // Store low 64 bits of result
    PEXTRQ $1, X0, hi+24(FP) // Store high 64 bits of result
    RET
