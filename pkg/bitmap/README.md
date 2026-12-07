# pkg/bitmap

`bitmap` provides unified interfaces and high-performance implementations for bitmap collections and rank-select structures. These structures are optimized for memory efficiency, execution speed, and allocation-free hot paths.

## Interface Contracts

The package defines two core interfaces:

1. **`Bitmap`**: The base contract for standard collections, supporting mutative insertions/deletions, membership queries, iteration, and bitwise logical operations (Union, Intersection).
2. **`RankSelectBitmap`**: Extends `Bitmap` with rank/select query capabilities:
   * `Rank(x)`: Counts elements $\le x$.
   * `Select(k)`: Returns the $k$-th smallest element ($1$-based).

---

## Implementations

* **`DenseBitmap`**: Backed by high-performance 64-bit aligned `wordvector`. Best for dense or tightly clustered ranges of integers.
* **`SparseBitmap`**: Segmented dynamic map of `wordvector` blocks (each segment covers 65,536 bits). Prevents memory blowup on scattered keys while maintaining rapid, word-aligned updates.
* **`WAHBitmap`**: Compressed Word-Aligned Hybrid bitmap. Achieves near-optimal compression for contiguous blocks of bits but is slow for active mutations due to full compression cycles.
* **`EWAHBitmap`**: Compressed Enhanced Word-Aligned Hybrid bitmap. Like `WAHBitmap` but with full 32-bit (rather than 31-bit) dirty/literal words and wider run-length counters, which the source paper shows never inflates past the uncompressed size (within 0.1%) and lets a decoder skip whole runs of dirty words instead of touching every one.
* **`RoaringBitmap`**: A wrapper around `github.com/RoaringBitmap/roaring` that dynamically changes sub-container representations (Array, Bitmap, or Run) to balance speed and compression.

---

## Space Footprint Comparison (Bytes)

| Distribution | Dense (Wordvector) | Sparse (Wordvector) | WAH | Roaring (Wrapper) | Optimal choice |
|---|---|---|---|---|---|
| **Dense (Contiguous 10K)** | 2,080 B | 8,296 B | **8 B** | 8,202 B | **WAH** |
| **Sparse Scattered (1K over 1M range)** | 158,088 B | 132,016 B | 7,744 B | **2,038 B** | **Roaring** |
| **Periodic/Structured (every 10th to 100K)** | 16,416 B | 16,544 B | **12,904 B** | 15,096 B | **WAH** |

---

## Operations Performance Comparison (Throughput)

All benchmarks are measured in nanoseconds per operation (`ns/op`). Lower is faster.

| Operation / Benchmark | Dense (Wordvector) | Sparse (Wordvector) | WAH | Roaring (Wrapper) |
|---|---|---|---|---|
| **Add/Sequential** | **25.25 ns** | 29.53 ns | 49,640.00 ns | 30.07 ns |
| **Add/Random** | **20.31 ns** | 32.41 ns | 29,965,622.00 ns | 120.80 ns |
| **Contains** | **16.84 ns** | 20.03 ns | 256,357.00 ns | 17.48 ns |
| **Union ($\cup$)** | 4,294 ns | **4,164 ns** | 234,111 ns | 4,284 ns |
| **Intersection ($\cap$)** | 10,603 ns | **3,877 ns** | 214,315 ns | 9,650 ns |
| **Rank** (Default/Uncached) | 368.00 ns | 791.70 ns | 270,056.00 ns | **288.80 ns** |
| **Select** (Default/Uncached) | 5,807 ns | 8,354 ns | 247,912.00 ns | **456.90 ns** |

---

## Static Query Acceleration via Bitvectors

For bitmaps supporting the `Bitvector()` representation (`Dense` and `WAH`), query latencies can be accelerated **10x to 15x faster than Roaring** (reaching **17–43 ns**) by constructing static query indexes on the unchanged underlying bitvector:

* **Rank (BV_Rank9 Index)**: **17.80 ns** (Dense) | **26.00 ns** (WAH)
* **Rank (BV_Interleaved Index)**: **20.41 ns** (Dense) | **33.46 ns** (WAH)
* **Select (BV_Clark Index)**: **43.53 ns** (Dense) | **61.46 ns** (WAH)
* **Select (BV_RRR Index)**: **84.11 ns** (Dense) | **132.90 ns** (WAH)

---

## Architectural Guidelines

1. **Default Option**: Use **`RoaringBitmap`** as the general-purpose container. It dynamically manages container formats to keep memory consumption low while ensuring high performance.
2. **High-Frequency Clustered Scopes**: Use **`DenseBitmap`** for intense writes and reads confined to a known, small range ($< 10^6$), as it runs basic mutations and checks in under **25 ns**.
3. **Write-Heavy Sparse Indices**: Use **`SparseBitmap`** for scattered/unbounded ranges with frequent writes, outperforming Roaring on bulk bitwise `Union` and `Intersection` logic.
4. **Historical Archive/Cold Storage**: Use **`WAHBitmap`** solely for serialized/compressed read-mostly cold storage where memory budget constraints are critical.
