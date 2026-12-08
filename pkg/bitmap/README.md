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
* **`EWAHBitmap`**: Compressed Enhanced Word-Aligned Hybrid bitmap. Like `WAHBitmap` but with full 32-bit (rather than 31-bit) dirty/literal words and wider run-length counters, which the source paper shows never inflates past the uncompressed size (within 0.1%) and lets a decoder skip whole runs of dirty words instead of touching every one. Both `WAHBitmap` and `EWAHBitmap` merge same-type operands in `Union`/`Intersection` by walking their compressed run-length streams directly (O(number of runs)) rather than decompressing either side.
* **`RoaringBitmap`**: A wrapper around `github.com/RoaringBitmap/roaring` that dynamically changes sub-container representations (Array, Bitmap, or Run) to balance speed and compression.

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
| **Add/Sequential** | 29.33 ns | 38.50 ns | **11.29 ns** | 26.36 ns | 22.65 ns |
| **Add/Random** | **21.87 ns** | 39.39 ns | 141,718.00 ns | 126,022.00 ns | 157.30 ns |
| **Contains** | 19.53 ns | 22.75 ns | 408.90 ns | **16.97 ns** | 23.28 ns |
| **Union ($\cup$)** | 7,419 ns | 6,698 ns | 26,183 ns | 22,085 ns | **6,322 ns** |
| **Intersection ($\cap$)** | 5,674 ns | **4,867 ns** | 26,879 ns | 22,984 ns | 10,748 ns |
| **Rank** (Default/Uncached) | **271.90 ns** | 581.50 ns | 915.90 ns | 834.00 ns | 332.00 ns |
| **Select** (Default/Uncached) | **536.00 ns** | 2,770 ns | 2,168 ns | 1,703 ns | 797.30 ns |

(Measured on an isolated 8-core Intel i7-6820HQ with no competing load, via
`go test ./pkg/bitmap -bench .`; treat absolute ns/op as indicative, not
guaranteed across hardware or re-runs - this benchmark suite shows real
run-to-run variance of roughly 15-30% on the non-O(1)-amortized rows even in
isolation. `WAH`'s and `EWAH`'s `Add/Random` cost rises with how much of the
structure a random key must displace through, so unlike the other
O(1)-amortized columns their ns/op is not a single hardware constant - it is
reported here at the same 100K-key, mod-10M-range workload as the other
implementations for comparability.)

`WAH`'s and `EWAH`'s Union/Intersection numbers above reflect a
compressed-domain merge, not the decompress-based one the original figures
(234,111 ns / 214,315 ns) were measured against: `Union`/`Intersection` used
to always decompress both operands into raw bitvectors, combine them
byte-wise, and recompress - O(universe size) regardless of how compressible
the inputs were. Both now walk the two operands' compressed run-length
streams directly, in O(number of runs), whenever both operands share the
same concrete type (`WAHBitmap`-`WAHBitmap` or `EWAHBitmap`-`EWAHBitmap`); a
mixed-type operand still falls back to the decompress-based path. The
~8x-9x improvement above is on this benchmark's moderately-dense,
poorly-compressible 20K-bit input (mostly literal words, close to the worst
case for a run-based merge); a sparse or long-run-heavy input of
1,000,000+ bits sees orders-of-magnitude larger gains instead (a single long
clean/fill run merges in close to O(1) rather than O(universe size) -
confirmed by `BenchmarkUnionLarge`/`BenchmarkIntersectionLarge` in
`pkg/bitmap/bitmap_benchmark_test.go`, which measure a few hundred ns/op on a
2,000,000-bit single-run input versus tens of thousands of ns/op on the same
universe's sparse, many-run distribution - still two-to-three orders of
magnitude apart, even though both figures carry more run-to-run variance
than the smaller, 20K-bit benchmark above).

Every implementation's `Add/Sequential`, `Contains`, `Union`, `Intersection`,
`Rank`, and `Select` numbers above were re-measured end to end (not just
`WAH`/`EWAH`'s merge path), since a prior version of this table predates the
`pkg/bitmap`/`pkg/bitvector` word-domain rewrite that also reworked `WAH`'s
representation - none of the old absolute numbers should be treated as
current. The effect is starkest for `WAH` itself: `Add/Sequential` and
`Contains` are now ~4,400x and ~627x faster than the pre-rewrite figures
(49,640 ns and 256,357 ns) respectively, since `Add` no longer has to
decompress and recompress the whole structure on every mutation. `Dense`,
`Sparse`, and `Roaring` were never on that slow path and land in the same
ballpark as before (within the ~15-30% run-to-run variance noted above) -
they were re-measured for an accurate baseline, not because they regressed
or improved structurally.

---

## Static Query Acceleration via Bitvectors

For bitmaps supporting the `Bitvector()` representation (`Dense`, `WAH`, and `EWAH` - the three backed by a contiguous bit representation, per the library's Bitvector Exporter convention), query latencies can be accelerated **~5x to ~12x faster than Roaring's own default Rank/Select** (reaching **~27–161 ns**) by constructing static query indexes on the unchanged underlying bitvector:

* **Rank (BV_Rank9 Index)**: **34.27 ns** (Dense) | 57.27 ns (WAH) | 40.60 ns (EWAH)
* **Rank (BV_Interleaved Index)**: **26.56 ns** (Dense) | 43.86 ns (WAH) | 42.76 ns (EWAH)
* **Select (BV_Clark Index)**: **91.87 ns** (Dense) | 118.60 ns (WAH) | 153.50 ns (EWAH)
* **Select (BV_RRR Index)**: **113.80 ns** (WAH) | 141.90 ns (Dense) | 160.90 ns (EWAH)

(Compare to this table's own Roaring baseline above: 332.00 ns default Rank, 797.30 ns default Select. Measured in the same isolated run as the Operations Performance table above; expect similar run-to-run variance.)

---

## Architectural Guidelines

1. **Default Option**: Use **`RoaringBitmap`** as the general-purpose container. It dynamically manages container formats to keep memory consumption low while ensuring high performance.
2. **High-Frequency Clustered Scopes**: Use **`DenseBitmap`** for intense writes and reads confined to a known, small range ($< 10^6$), as it runs basic mutations and checks in well under **100 ns** (see `Add`/`Contains` above).
3. **Write-Heavy Sparse Indices**: Use **`SparseBitmap`** for scattered/unbounded ranges with frequent writes; it clearly outperforms Roaring on bulk `Intersection` (see table above) and is roughly on par with it on `Union`.
4. **Historical Archive/Cold Storage**: Use **`WAHBitmap`** or **`EWAHBitmap`** for serialized/compressed read-mostly cold storage where memory budget constraints are critical; the two are close enough in both space and speed (see the tables above) that the choice mostly comes down to interoperability with an existing WAH/EWAH wire format, not a clear performance winner either way.
