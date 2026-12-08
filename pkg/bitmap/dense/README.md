# DenseBitmap

A flat, uncompressed bitmap backed by a contiguous `wordvector.Wordvector`:
one bit per representable integer, stored word-aligned and grown
geometrically (doubling) as larger values are added. This is the simplest
possible `bitmap.Bitmap` representation — no compression, no indirection —
which makes it the fastest option for dense or tightly clustered key ranges,
at the cost of allocating memory proportional to the *largest* value held,
not to the number of values actually present.

## Theoretical Foundation

No dedicated research paper is cited for this structure in
`papers/REFERENCES.md`. A flat bit array ("bitset") indexed directly by
value is a standard, decades-old baseline data structure, not a published
algorithm — there is nothing novel to attribute here beyond the underlying
`wordvector` word-packing utility it is built on.

- **Core Principle**: Represent a set of non-negative integers as a bit
  array of length `max(x)+1`, where bit `x` is `1` iff `x` is a member.
  `Add`/`Contains`/`Remove` become direct word-aligned bit reads/writes;
  `Union`/`Intersection` become word-wise OR/AND over the two (possibly
  padded) underlying buffers when both operands are `DenseBitmap`.
- **Note**: `Add` grows the backing `wordvector` by doubling (not by exactly
  `x+1` bits) to amortize reallocation cost, and explicitly refuses to grow
  past `x == math.MaxUint64` (which would require `2^64` bits, overflowing
  `uint64`) rather than panicking.

## Complexity

- **Time**: `Add`/`Contains`/`Remove` are O(1) (amortized O(1) for `Add`,
  including the occasional doubling reallocation). `Union`/`Intersection`
  are O(bits) when both operands are `DenseBitmap` (word-wise merge over the
  padded buffers), or O(other's cardinality) via `ForEach` for a mixed-type
  operand. `Rank` and `Select` are both O(bits) by default — a linear
  popcount scan over the word array — unless accelerated by an external
  static index (see below).
- **Space**: O(max value added), not O(cardinality) — a single far-out bit
  forces allocation of the entire range below it. This is the structure's
  defining trade-off: excellent for dense/clustered data, poor for sparse,
  widely-scattered keys.

## When to Use

Per `pkg/bitmap/README.md`'s measured comparison tables, `DenseBitmap` wins
on raw mutation/lookup throughput for small, known ranges: fastest
`Add/Random` (21.87 ns) and `Select` (536.00 ns), and fastest default `Rank`
(271.90 ns) among the five implementations, with `Contains` (19.53 ns) and
`Add/Sequential` (29.33 ns) close to the best. Its space cost is the worst
of the five on the scattered-key workload (158,088 B for 1K keys over a 1M
range) since it must materialize the whole range, but it is competitive on
dense/periodic workloads (2,080 B / 16,416 B).

Use `DenseBitmap` for "High-Frequency Clustered Scopes" (per the parent
README's Architectural Guidelines): intense reads/writes confined to a
known, small range (well under `10^6`). For scattered or unbounded keys,
prefer [`SparseBitmap`](../sparse/README.md) (avoids the full-range
allocation) or [`RoaringBitmap`](../roaring/README.md) (best space on
scattered data). For read-mostly, compressed cold storage, prefer
[`WAHBitmap`](../wah/README.md) or [`EWAHBitmap`](../ewah/README.md).

`DenseBitmap` also exposes its underlying representation via
`Bitvector() bitvector.Bitvector`, per the library's Bitvector Exporter
convention for implementations backed by a contiguous bit representation.
This lets an external static rank-select index (e.g. `Rank9`, `Interleaved`,
`Clark`, `RRR`) be built directly over the unchanged bitvector, accelerating
`Rank` to as low as 26.56 ns and `Select` to as low as 91.87 ns — both the
best of the three bitvector-exporting implementations (`Dense`, `WAH`,
`EWAH`) for `Rank`, roughly on par with `WAH` for `Select`. Of the five
implementations in this package, only `Dense`, `WAH`, and `EWAH` support
this acceleration path; `SparseBitmap` (map-of-segments) and `RoaringBitmap`
(wrapped third-party containers) are not backed by one contiguous bit
representation and do not expose `Bitvector()`.
