# RoaringBitmap

A thin wrapper around the independently maintained
`github.com/RoaringBitmap/roaring` library, which partitions the 32-bit key
space into 65,536-value chunks and lets each chunk independently choose the
cheaper of an array container (for sparse chunks), a bitmap container (for
dense chunks), or a run container (for long contiguous runs), converting
between them dynamically as density changes. Unlike the other four
implementations in this package, which each commit to a single fixed
representation, `RoaringBitmap` adapts its representation per chunk to
balance speed and compression automatically.

## Theoretical Foundation

- **Paper**: Consistently faster and smaller compressed bitmaps with Roaring
- **Authors**: Daniel Lemire, Gregory Ssi-Yan-Kai, and Owen Kaser
- **Year**: 2016
- **Venue**: Software: Practice and Experience, 46(11), 1547-1569 (arXiv:1603.06549)
- **Core Principle**: Partition the key universe into chunks of `2^16`
  values each. Each chunk is stored as whichever container format is
  cheapest for its current density — an array of explicit values when
  sparse, a dense 65,536-bit bitmap when dense, or a run-length-encoded list
  of ranges when long contiguous runs dominate — and containers convert
  between these formats dynamically as values are added or removed.
- **Note**: This implementation is a wrapper that delegates all storage and
  algorithmic logic to the external library, which implements the paper's
  hybrid container format directly; `papers/REFERENCES.md` records no
  independent paper-vs-code algorithmic re-verification here beyond
  confirming the delegation. Because the wrapped library addresses values as
  `uint32`, `Add`/`Contains`/`Remove`/`Rank` all reject (or saturate, for
  `Rank`) any `x > 0xFFFFFFFF` — unlike the other four implementations in
  this package, which address the full `uint64` domain via `wordvector`.
  This wrapper also never enables the underlying library's copy-on-write
  mode, so a bitmap returned by `Union`/`Intersection` is always fully
  independent of its source and safe to mutate concurrently with it.

## Complexity

- **Time**: `Add`/`Contains`/`Remove` are effectively O(1) amortized per the
  underlying library's container dispatch. `Union`/`Intersection` use the
  library's own `Or`/`And` when both operands are `RoaringBitmap` (its own
  container-aware merge logic), or fall back to `Clone` plus per-element
  `ForEach` insertion for a mixed-type operand. `Rank`/`Select` delegate
  directly to the library's own rank/select implementations.
- **Space**: Adaptive per chunk — close to an array's size when sparse,
  close to a flat bitmap's size when dense, and close to a run-length
  encoding's size when long contiguous runs dominate; the library converts
  automatically rather than requiring the caller to pick.

Measured in `pkg/bitmap/README.md`'s benchmarks: `RoaringBitmap` posts the
**best space usage on scattered sparse data** (2,038 B for 1K keys over a
1M range — one to two orders of magnitude better than every other
implementation) and the **fastest Union** (6,322 ns). Its `Add/Random`
(157.30 ns) handles out-of-order insertion far better than `WAHBitmap`'s or
`EWAHBitmap`'s compressed formats (which cost tens of thousands of ns per
random insert), though it is slower than `DenseBitmap`'s or
`SparseBitmap`'s direct addressing (21.87 ns / 39.39 ns) for that case.
`Intersection` (10,748 ns) is slower here than `DenseBitmap`'s (5,674 ns) or
`SparseBitmap`'s (4,867 ns) in this specific benchmark. Default `Rank`
(332.00 ns) and `Select` (797.30 ns) are both the second-fastest of the
five implementations, behind only `DenseBitmap`.

## When to Use

Use `RoaringBitmap` as the **default, general-purpose container** (per the
parent README's Architectural Guidelines): it dynamically manages container
formats to keep memory low while staying competitive on throughput across
most workloads, and it is the clear space winner for scattered, unbounded
keys. Prefer [`DenseBitmap`](../dense/README.md) instead for intense
reads/writes confined to a small, known range; prefer
[`SparseBitmap`](../sparse/README.md) for write-heavy scattered indices
where bulk `Intersection` throughput matters most; prefer
[`WAHBitmap`](../wah/README.md) or [`EWAHBitmap`](../ewah/README.md) for
read-mostly compressed cold storage. Note also that `RoaringBitmap`
addresses only the 32-bit key domain (`uint32` under the hood); for keys
that may exceed `2^32-1`, one of the other four implementations is
required.

`RoaringBitmap` does **not** expose a `Bitvector()` method and is not a
Bitvector Exporter per the library's convention: its containers are owned
and managed entirely by the wrapped third-party library, not a single
contiguous bit representation this package controls, so there is no
bitvector an external static rank-select index could be built over. Of the
five implementations in this package, only [`DenseBitmap`](../dense/README.md),
[`WAHBitmap`](../wah/README.md), and [`EWAHBitmap`](../ewah/README.md)
support that acceleration path — though note `RoaringBitmap`'s own native
`Rank`/`Select` (332.00 ns / 797.30 ns) already beat `DenseBitmap`'s,
`WAHBitmap`'s, and `EWAHBitmap`'s *default, unaccelerated* `Rank`/`Select`
figures; it is only against their externally-indexed, bitvector-accelerated
variants (as low as ~27-161 ns) that Roaring's default queries fall behind.
