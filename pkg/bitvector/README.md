# bitvector

`bitvector` provides high-performance, memory-efficient bit-level vector interfaces and primitives for the Synopsis library. These primitives allow sketches and probabilistic structures to read, write, and manipulate arbitrary-width integers at exact bit offsets without memory allocations.

## Interface Definition

The core contract is the `Bitvector` interface, defined in [bitvector.go](file:///home/mortz/Workspace/Synopsis/pkg/bitvector/bitvector.go):

```go
type Bitvector interface {
	OnesInRange(offset uint64, width uint64) (uint64, error)
	ZerosInRange(offset uint64, width uint64) (uint64, error)
	LeadingZerosInRange(offset uint64, width uint64) (uint64, error)
	TrailingZerosInRange(offset uint64, width uint64) (uint64, error)
	Uint64(offset uint64, width uint64) (uint64, error)
	Uint32(offset uint64, width uint64) (uint32, error)
	Uint16(offset uint64, width uint64) (uint16, error)
	Uint8(offset uint64, width uint64) (uint8, error)
	SetUint64(offset uint64, width uint64, value uint64) (Bitvector, error)
	SetUint32(offset uint64, width uint64, value uint32) (Bitvector, error)
	SetUint16(offset uint64, width uint64, value uint16) (Bitvector, error)
	SetUint8(offset uint64, width uint64, value uint8) (Bitvector, error)
	Range(offset uint64, width uint64) (Bitvector, error)
	SetRange(offset uint64, width uint64, data []byte) (Bitvector, error)
	Bits() uint64
	String() string
	Space() uint64
}
```

## Implementations

- **[bytevector](./bytevector)**: A standard implementation using a `[]byte` slice. Versatile and memory-compact for small structures. Optimized for 64-bit hardware where possible.
- **[wordvector](./wordvector)**: A high-performance implementation using a `[]uint64` slice.
- **[simdvector](./wordvector)**: A hardware-accelerated extension of `wordvector` that uses **AVX2 SIMD instructions** (Muła popcount and Zero-Skip) for maximum throughput on AMD64 systems.

## Performance Highlights

| Operation | Standard (Wordvector) | **Optimized (Simdvector / Fast-Path)** | **Improvement** |
| :--- | :--- | :--- | :--- |
| **Elias-Fano Rank** | $O(N)$ (Linear Scan) | **$O(1)$ Average (Zero-Select Index)** | **55,000x faster** |
| **Bulk Load (SetRange)** | ~900,000 ns/op | **~63,000 ns/op (Word-aligned)** | **14x faster** |
| **Ones Count (Popcount)** | Baseline | **AVX2 SIMD Accelerated** | **2.3x faster** |
| **Search (Leading Zeros)** | Baseline | **AVX2 Zero-Skip** | **13x faster** |

## Key Capabilities

- **Arbitrary Bit-Width Offsets**: Allows packing values of non-standard widths (e.g., a 6-bit bucket size or a 12-bit hash value) into a contiguous block.
- **Fast Search Primitives**: High-performance popcount, leading-zero, and trailing-zero counting inside specific sub-ranges.
- **SIMD Zero-Skip**: Accelerated searching in sparse bitsets by checking 256 bits at a time using `VPTEST`.
- **Automatic Extension**: Implementations can dynamically resize and extend as values are set at offset ranges exceeding the initial size.
- **Zero Allocations**: Built to avoid heap allocations on hot execution paths to satisfy the core Synopsis library philosophy.
