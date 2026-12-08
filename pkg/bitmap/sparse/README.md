# SparseBitmap

A segmented, map-addressed bitmap: the key space is partitioned into fixed
65,536-bit (8 KB) segments, each backed by its own `wordvector.Wordvector`,
and segments are allocated lazily on first write and freed once their last
bit is cleared. This keeps memory proportional to the number of *occupied*
segments rather than to the largest key held, trading `DenseBitmap`'s direct
O(1) addressing for a map lookup per operation in exchange for avoiding the
full-range allocation blowup `DenseBitmap` suffers on scattered, unbounded
keys.

## Theoretical Foundation

No dedicated research paper is cited for this structure in
`papers/REFERENCES.md`. Segmenting a flat bitset into fixed-size,
lazily-allocated, map-keyed blocks is a standard engineering technique for
sparse bit sets, not a published algorithm — there is no specific paper to
attribute beyond the `wordvector` word-packing utility each segment reuses.

- **Core Principle**: Split the integer domain into blocks of
  `SegmentSize = 65536` bits; map each block index to its own `Wordvector`
  only when it holds at least one set bit. `Add`/`Contains`/`Remove` compute
  `segIdx = x / SegmentSize` and `offset = x % SegmentSize`, look up (or
  lazily create) that segment's `Wordvector`, and operate on it directly.
  `Remove` additionally scans the segment after clearing the bit and deletes
  the segment from the map entirely once it holds zero ones, so idle regions
  of the key space cost nothing.
- **Note**: Because segments live in a `map[uint64]*wordvector.Wordvector`,
  iteration order is not naturally sorted — `ForEach`, `Rank`, and `Select`
  all collect and sort the active segment keys first before scanning, which
  the implementation does explicitly via `sort.Slice`.

## Complexity

- **Time**: `Add`/`Contains` are O(1) average (one map lookup plus a
  word-aligned bit op). `Remove` is O(SegmentSize) in the worst case, since
  it must re-scan the whole segment's ones count to decide whether to free
  it. `Union`/`Intersection` are O(total occupied segments) when both
  operands are `SparseBitmap` (segment-by-segment word-wise merge), or
  O(other's cardinality) via `ForEach` otherwise. `Rank` is O(number of
  segments) — it must inspect every segment in the map to total ones below
  and within the target segment, unlike `DenseBitmap`'s direct range scan.
  `Select` additionally sorts segment keys (O(s log s) for `s` segments)
  before a linear scan.
- **Space**: O(occupied segments x SegmentSize/8 bytes), plus a fixed
  per-segment map/slice overhead (`Space()` charges ~24 bytes per segment
  entry plus ~48 bytes of approximate map overhead) — proportional to how
  much of the key space is actually touched, not to the largest key.

## When to Use

Per `pkg/bitmap/README.md`'s measured comparison tables, `SparseBitmap`
posts the **best Intersection** throughput of all five implementations
(4,867 ns) and the second-best Union (6,698 ns, just behind Roaring's
6,322 ns), making it strong for write-heavy, scattered/unbounded-range
workloads with frequent set operations. Its `Add/Random` (39.39 ns) and
`Contains` (22.75 ns) are close to `DenseBitmap`'s, without `DenseBitmap`'s
full-range allocation cost — on the sparse-scattered workload (1K keys over
a 1M range) it uses 132,016 B versus `DenseBitmap`'s 158,088 B. Its weakest
numbers are `Add/Sequential` (38.50 ns, slowest of the five, due to map
overhead per segment) and `Select` (2,770 ns, also the slowest), since
segment-key sorting and per-segment scanning add overhead a flat array
avoids.

Use `SparseBitmap` for "Write-Heavy Sparse Indices" (per the parent
README's Architectural Guidelines): scattered or unbounded key ranges with
frequent writes, where it clearly outperforms `RoaringBitmap` on bulk
`Intersection` and is roughly on par with it on `Union`. For the best raw
space efficiency on highly scattered data, prefer
[`RoaringBitmap`](../roaring/README.md) instead (2,038 B on the same
scattered-key benchmark). For dense/clustered small ranges, prefer
[`DenseBitmap`](../dense/README.md). For compressed cold storage, prefer
[`WAHBitmap`](../wah/README.md) or [`EWAHBitmap`](../ewah/README.md).

`SparseBitmap` does **not** expose a `Bitvector()` method and is not a
Bitvector Exporter per the library's convention: its storage is a map of
independent, non-contiguous segment buffers rather than one contiguous bit
representation, so there is no single bitvector an external static
rank-select index (`Rank9`, `Clark`, etc.) could be built over. Of the five
implementations in this package, only [`DenseBitmap`](../dense/README.md),
[`WAHBitmap`](../wah/README.md), and [`EWAHBitmap`](../ewah/README.md)
support that acceleration path.
