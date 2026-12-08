# WAHBitmap (Word-Aligned Hybrid)

A compressed bitmap representation using 32-bit words that self-describe
their own kind: a literal word (MSB = 0) stores 31 bits of raw bitmap data,
while a fill word (MSB = 1) encodes a long run of all-0 or all-1
"literal-groups" via a fill-type bit plus a 30-bit run-length counter. This
achieves near-optimal compression on long contiguous runs of bits, at the
cost of expensive mutation — inserting into the middle of a compressed run
can require splitting and rewriting a large span of the word stream.

## Theoretical Foundation

- **Paper**: An Efficient Compression Scheme For Bitmap Indices
- **Authors**: Kesheng Wu, Ekow J. Otoo, and Arie Shoshani
- **Year**: 2004
- **Venue**: Lawrence Berkeley National Laboratory Technical Report LBNL-49626
- **Core Principle**: For a `w`-bit word (`w = 32` here), a literal word has
  MSB = 0 with the remaining `w-1 = 31` bits holding literal bitmap data; a
  fill word has MSB = 1, the next bit is the fill type (0-fill or 1-fill),
  and the remaining `w-2 = 30` bits hold the fill length measured in
  literal-groups — matching the paper's Lemma 1 bound of a single fill word
  covering up to `2^(w-2)-1` literal-groups.
- **Note**: `Union`/`Intersection` walk both operands' compressed run-length
  streams directly (`mergeWAH`, O(number of runs)) whenever both are
  `WAHBitmap`, rather than decompressing either side first — this is the
  paper's own central contribution (compressed-domain merging), and the
  package keeps the old decompress-based bodies only as a frozen fuzz oracle
  and as the fallback for a mixed-type `bitmap.Bitmap` operand. A prior
  implementation decompressed, merged, and recompressed unconditionally
  (O(universe size)); the rewrite made `Add/Sequential` and `Contains`
  roughly 4,400x and 627x faster, respectively, since mutation no longer
  needs to decompress and recompress the whole structure.

## Complexity

- **Time**: `Add/Sequential` (appending to a growing run) is close to O(1)
  amortized; `Add/Random` (inserting into the middle of an existing
  compressed run) is far more expensive, since it may need to split and
  rewrite the run it lands in. `Contains` is a linear scan over the word
  stream to locate the run covering the target index — O(number of words),
  not O(1). `Union`/`Intersection` are O(number of runs) via the
  compressed-domain merge, degrading toward O(universe size) only on the
  decompress-based fallback path for mixed operand types. `Rank`/`Select`
  are linear scans over the word stream.
- **Space**: Near-optimal for contiguous or long-run data; a literal word's
  wasted MSB can inflate the compressed size up to ~3% above the
  uncompressed size in the worst case, per the grounding paper.

Measured in `pkg/bitmap/README.md`'s benchmarks: `Add/Sequential` is the
**fastest of all five implementations** (11.29 ns), but `Add/Random` is
**the slowest by far** (141,718 ns) — displacing an existing run costs far
more than appending to one. `Contains` (408.90 ns) is also among the
slowest, since it cannot binary-search a self-describing word stream.
`Union`/`Intersection` (26,183 ns / 26,879 ns) reflect the compressed-domain
merge on a moderately-dense, poorly-compressible 20K-bit benchmark input —
close to EWAH's numbers, both much faster than the old decompress-based
path, and orders of magnitude faster still (a few hundred ns) on a
sparse or long-run-heavy multi-million-bit input where a single fill run
merges in close to O(1). `Rank` (915.90 ns) and `Select` (2,168 ns) are
the slowest default (uncached) figures in the table. On space, `WAHBitmap`
wins the sparse-scattered distribution (7,744 B for 1K keys over a 1M
range) but loses to `EWAHBitmap` on the dense-contiguous (1,292 B vs.
1,256 B) and periodic/structured (12,904 B vs. 12,504 B) distributions.

## When to Use

Use `WAHBitmap` for "Historical Archive/Cold Storage" (per the parent
README's Architectural Guidelines): read-mostly, serialized/compressed data
under tight memory budgets, where append-style construction dominates over
random-access mutation. Its close sibling, [`EWAHBitmap`](../ewah/README.md),
is similar enough in both space and speed that the choice mostly comes down
to wire-format interoperability rather than a clear performance winner —
`WAHBitmap` is somewhat better on sparse-scattered data and has the fastest
sequential `Add` of the five implementations, while `EWAHBitmap` wins on
dense/periodic space and has the fastest `Contains`. Avoid `WAHBitmap` (and
`EWAHBitmap`) for workloads with frequent random-order mutation — use
[`DenseBitmap`](../dense/README.md) or [`SparseBitmap`](../sparse/README.md)
instead, or [`RoaringBitmap`](../roaring/README.md) as the general-purpose
default.

`WAHBitmap` exposes its underlying representation via
`Bitvector() bitvector.Bitvector`, per the library's Bitvector Exporter
convention, letting an external static rank-select index be built over the
unchanged word stream. This accelerates `Rank` to as low as 43.86 ns
(Interleaved index, versus 915.90 ns default) and `Select` to as low as
113.80 ns (RRR index — the best RRR figure of the three bitvector-exporting
implementations, versus 2,168 ns default). Of the five implementations in
this package, only `WAHBitmap`, [`DenseBitmap`](../dense/README.md), and
[`EWAHBitmap`](../ewah/README.md) support this acceleration path;
[`SparseBitmap`](../sparse/README.md) and
[`RoaringBitmap`](../roaring/README.md) do not expose `Bitvector()`.
