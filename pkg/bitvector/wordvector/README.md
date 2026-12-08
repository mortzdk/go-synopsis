# Wordvector & Simdvector

The `wordvector` package provides high-performance implementations of the `Bitvector` interface backed by a `uint64` slice. 

## Implementations

### 1. `Wordvector` (Standard)
A concrete, high-performance implementation optimized for 64-bit architectures, leveraging `math/bits` for efficient counting and manipulation. It processes 64 bits at a time.

### 2. `Simdvector` (Accelerated)
An extension of `Wordvector` that uses **AVX2 SIMD instructions** to achieve extreme throughput for range-based operations. 

- **Popcount Acceleration**: Uses the Muła algorithm (`VPSHUFB`) to count ones across 256-bit blocks in a few CPU cycles.
- **Zero-Skip Optimization**: Uses `VPTEST` to rapidly leapfrog over large ranges of zeros in sparse bitsets, accelerating `LeadingZerosInRange` and `TrailingZerosInRange` by over 10x.

## Parameters

- **bits** (`uint64`): The total number of bits the vector should hold, passed to `New(bits uint64) *Wordvector` and `NewSimd(bits uint64) *Simdvector`. The backing `[]uint64` slice is allocated up front to exactly fit this many bits (rounded up to the nearest 64-bit word), so a larger value reserves more memory immediately. `NewSimd` takes the same parameter and simply builds a `Wordvector` of that size underneath before layering SIMD-accelerated operations on top of it.

## Usage

```go
import (
	"github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
)

// Standard 64-bit optimized vector
wv := wordvector.New(1024)

// SIMD-accelerated vector (AVX2)
sv := wordvector.NewSimd(1024)

// Both implement the same Bitvector interface
sv.SetUint64(10, 64, 0xDEADBEEFCAFEBABE)
ones, _ := sv.OnesInRange(0, 1024)
```

## Implementation Details

- **Backing Storage**: `[]uint64`
- **Bit Mapping**: Native Mapping (MSB-first on Big Endian, LSB-first on Little Endian). Bit index 0 maps to the host's native bit 0 of the first word.
- **Hardware Detection**: Automatically falls back to standard `math/bits` logic on non-AMD64 or non-AVX2 hardware.
- **Interface**: Strictly implements the `bitvector.Bitvector` interface.
