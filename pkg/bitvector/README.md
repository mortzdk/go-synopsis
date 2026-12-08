# bitvector

`bitvector` provides high-performance, memory-efficient bit-level vector interfaces and primitives for the Synopsis library. These primitives allow sketches and probabilistic structures to read, write, and manipulate arbitrary-width integers at exact bit offsets without memory allocations.

## Interface Definition

The core contract is the `Bitvector` interface, defined in [bitvector.go](bitvector.go):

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
| **Ones Count (Popcount)** | 8,927 ns/op | **6,560 ns/op (AVX2 SIMD Accelerated)** | **~1.4x faster** |
| **Search (Leading Zeros)** | 34,186 ns/op | **3,338 ns/op (AVX2 Zero-Skip)** | **~10x faster** |
| **Bulk Load (SetRange)** | **61,077 ns/op** | 61,935 ns/op | **~on par** (SetRange is memory-bandwidth-bound, not compute-bound, so AVX2 provides no measurable benefit here) |

(1,000,000-bit vectors, `BenchmarkWordvector_*`/`BenchmarkSimdvector_*` in
`pkg/bitvector/bitvector_benchmark_test.go`.)

## Parameters

Both concrete implementations share the same constructor shape: a single `size`/`bits uint64` parameter giving the number of bits the vector should hold up front (`bytevector.New(size uint64)`, `wordvector.New(bits uint64)`, `wordvector.NewSimd(bits uint64)`). Choosing this value larger reserves more memory immediately (rounded up to the nearest byte for `bytevector`, nearest 64-bit word for `wordvector`/`simdvector`); choosing it smaller saves memory up front but relies on the implementation's automatic growth (via `SetRange`) to extend storage later, which costs a reallocation. See each package's own README for details.

## Key Capabilities

- **Arbitrary Bit-Width Offsets**: Allows packing values of non-standard widths (e.g., a 6-bit bucket size or a 12-bit hash value) into a contiguous block.
- **Fast Search Primitives**: High-performance popcount, leading-zero, and trailing-zero counting inside specific sub-ranges.
- **SIMD Zero-Skip**: Accelerated searching in sparse bitsets by checking 256 bits at a time using `VPTEST`.
- **Automatic Extension**: Implementations can dynamically resize and extend as values are set at offset ranges exceeding the initial size.
- **Zero Allocations**: Built to avoid heap allocations on hot execution paths to satisfy the core Synopsis library philosophy.
