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

* **[`DenseBitmap`](dense/README.md)**: Backed by high-performance 64-bit aligned `wordvector`. Best for dense or tightly clustered ranges of integers.
* **[`SparseBitmap`](sparse/README.md)**: Segmented dynamic map of `wordvector` blocks (each segment covers 65,536 bits). Prevents memory blowup on scattered keys while maintaining rapid, word-aligned updates.
* **[`WAHBitmap`](wah/README.md)**: Compressed Word-Aligned Hybrid bitmap. Achieves near-optimal compression for contiguous blocks of bits but is slow for active mutations due to full compression cycles.
* **[`EWAHBitmap`](ewah/README.md)**: Compressed Enhanced Word-Aligned Hybrid bitmap. Like `WAHBitmap` but with full 32-bit (rather than 31-bit) dirty/literal words and wider run-length counters, which the source paper shows never inflates past the uncompressed size (within 0.1%) and lets a decoder skip whole runs of dirty words instead of touching every one. Both `WAHBitmap` and `EWAHBitmap` merge same-type operands in `Union`/`Intersection` by walking their compressed run-length streams directly (O(number of runs)) rather than decompressing either side.
* **[`RoaringBitmap`](roaring/README.md)**: A wrapper around `github.com/RoaringBitmap/roaring` that dynamically changes sub-container representations (Array, Bitmap, or Run) to balance speed and compression.

---

## Space Footprint Comparison (Bytes)

| Distribution | Dense (Wordvector) | Sparse (Wordvector) | WAH | EWAH | Roaring (Wrapper) | Optimal choice |
|---|---|---|---|---|---|---|
| **Dense (Contiguous 10K)** | 2,080 B | 8,296 B | 1,292 B | **1,256 B** | 8,202 B | **EWAH** |
| **Sparse Scattered (1K over 1M range)** | 158,088 B | 132,016 B | 7,744 B | 11,676 B | **2,038 B** | **Roaring** |
| **Periodic/Structured (every 10th to 100K)** | 16,416 B | 16,544 B | 12,904 B | **12,504 B** | 15,096 B | **EWAH** |

(Measured via `TestPrintSpaceUsage` in `pkg/bitmap/bitmap_benchmark_test.go`; all fills go through `Add`, which only ever appends literal/dirty words and never promotes a completed run into a compressed fill word - only the bulk `Compress` path does that, so even the two contiguous-run distributions above don't collapse to a handful of bytes the way a `Compress`-built bitmap would. EWAH's wider 32-bit literal/dirty words beat WAH's 31-bit ones on two of the three distributions, but lose on the sparse-scattered one, where its wider run-length counters cost more per isolated bit than they save.)

---

## Operations Performance Comparison (Throughput)

All benchmarks are measured in nanoseconds per operation (`ns/op`). Lower is faster.

| Operation / Benchmark | Dense (Wordvector) | Sparse (Wordvector) | WAH | EWAH | Roaring (Wrapper) |
|---|---|---|---|---|---|
| **Add/Sequential** | 22.04 ns | 30.79 ns | **8.812 ns** | 277.4 ns | 38.50 ns |
| **Add/Random** | **15.75 ns** | 28.67 ns | 122,481 ns | 117,234 ns | 120.50 ns |
| **Contains** | 17.18 ns | 21.26 ns | 397.80 ns | **16.31 ns** | 18.87 ns |
| **Union ($\cup$)** | 5,826 ns | **4,784 ns** | 194,746 ns | 179,048 ns | 5,488 ns |
| **Intersection ($\cap$)** | 5,719 ns | **4,573 ns** | 193,581 ns | 179,114 ns | 7,686 ns |
| **Rank** (Default/Uncached) | **203.3 ns** | 470.6 ns | 495.9 ns | 376.8 ns | 207.7 ns |
| **Select** (Default/Uncached) | **350.7 ns** | 1,092 ns | 1,093 ns | 907.4 ns | 373.0 ns |

(Measured on an isolated 8-core Intel i7-6820HQ with no competing load, via
`go test ./pkg/bitmap -bench .`; treat absolute ns/op as indicative, not
guaranteed across hardware or re-runs - this benchmark suite shows real
run-to-run variance of roughly 15-30% on the non-O(1)-amortized rows even in
isolation. `WAH`'s and `EWAH`'s `Add/Random` cost rises with how much of the
structure a random key must displace through, so unlike the other
O(1)-amortized columns their ns/op is not a single hardware constant - it is
reported here at the same 100K-key, mod-10M-range workload as the other
implementations for comparability.)

`WAH`'s and `EWAH`'s `Union`/`Intersection` numbers above reflect a
compressed-domain merge: `Union`/`Intersection` used to always decompress
both operands into raw bitvectors, combine them byte-wise, and recompress -
O(universe size) regardless of how compressible the inputs were. Both now
walk the two operands' compressed run-length streams directly, in O(number
of runs), whenever both operands share the same concrete type
(`WAHBitmap`-`WAHBitmap` or `EWAHBitmap`-`EWAHBitmap`); a mixed-type operand
still falls back to the decompress-based path. On this benchmark's
moderately-dense, poorly-compressible 20K-bit input (built from `i%2==0`/
`i%3==0` fills, so mostly literal words with few runs to skip), the
compressed-domain merge still costs ~179,000-195,000 ns/op - far more than
Dense/Sparse/Roaring's ~4,600-7,700 ns/op on the same input, since there is
almost no run structure here for the merge to exploit (close to the worst
case for a run-based merge). A sparse or long-run-heavy input of
1,000,000+ bits sees the real benefit instead (a single long clean/fill run
merges in close to O(1) rather than O(universe size) - confirmed by
`BenchmarkUnionLarge`/`BenchmarkIntersectionLarge` in
`pkg/bitmap/bitmap_benchmark_test.go`, which measure a few hundred ns/op on a
2,000,000-bit single-run input versus tens of thousands of ns/op on the same
universe's sparse, many-run distribution - two-to-three orders of magnitude
apart, with more run-to-run variance than the smaller, 20K-bit benchmark
above).

Every implementation's `Add/Sequential`, `Contains`, `Union`, `Intersection`,
`Rank`, and `Select` numbers above were re-measured end to end (not just
`WAH`/`EWAH`'s merge path), since a prior version of this table predates the
`pkg/bitmap`/`pkg/bitvector` word-domain rewrite that also reworked `WAH`'s
representation - none of the old absolute numbers should be treated as
current. The effect is starkest for `WAH` itself: `Add/Sequential` and
`Contains` are now ~5,630x and ~645x faster than the pre-rewrite figures
(49,640 ns and 256,357 ns) respectively, since `Add` no longer has to
decompress and recompress the whole structure on every mutation. `Dense`,
`Sparse`, and `Roaring` were never on that slow path and land in the same
ballpark as before (within the ~15-30% run-to-run variance noted above) -
they were re-measured for an accurate baseline, not because they regressed
or improved structurally.

---

## Static Query Acceleration via Bitvectors

For bitmaps supporting the `Bitvector()` representation (`Dense`, `WAH`, and `EWAH` - the three backed by a contiguous bit representation, per the library's Bitvector Exporter convention), query latencies can be accelerated **~4x to ~11x faster than Roaring's own default Rank/Select** (reaching **~18–98 ns**) by constructing static query indexes on the unchanged underlying bitvector:

* **Rank (BV_Rank9 Index)**: **18.47 ns** (Dense) | 24.87 ns (WAH) | 24.83 ns (EWAH)
* **Rank (BV_Interleaved Index)**: **21.93 ns** (Dense) | 30.30 ns (WAH) | 30.30 ns (EWAH)
* **Select (BV_Clark Index)**: **45.41 ns** (Dense) | 51.46 ns (WAH) | 51.12 ns (EWAH)
* **Select (BV_RRR Index)**: 98.16 ns (Dense) | **98.03 ns** (WAH) | 98.16 ns (EWAH)

(Compare to this table's own Roaring baseline above: 207.7 ns default Rank, 373.0 ns default Select. Measured in the same isolated run as the Operations Performance table above; expect similar run-to-run variance.)

---

## Architectural Guidelines

1. **Default Option**: Use **`RoaringBitmap`** as the general-purpose container. It dynamically manages container formats to keep memory consumption low while ensuring high performance.
2. **High-Frequency Clustered Scopes**: Use **`DenseBitmap`** for intense writes and reads confined to a known, small range ($< 10^6$), as it runs basic mutations and checks in well under **100 ns** (see `Add`/`Contains` above).
3. **Write-Heavy Sparse Indices**: Use **`SparseBitmap`** for scattered/unbounded ranges with frequent writes; it clearly outperforms Roaring on bulk `Intersection` (see table above) and is roughly on par with it on `Union`.
4. **Historical Archive/Cold Storage**: Use **`WAHBitmap`** or **`EWAHBitmap`** for serialized/compressed read-mostly cold storage where memory budget constraints are critical; the two are close in space (see the Space Footprint table above) and in bulk `Union`/`Intersection` throughput, but diverge sharply on single-bit operations (`WAH`'s representation makes `Add/Sequential` far cheaper, while `EWAH`'s makes `Contains` far cheaper - see the Operations Performance table above), so the right pick depends on whether the workload is write-heavy or read-heavy, not just on interoperability with an existing WAH/EWAH wire format.
