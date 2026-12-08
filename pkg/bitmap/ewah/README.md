# EWAHBitmap (Enhanced Word-Aligned Hybrid)

A compressed bitmap representation similar to `WAHBitmap`, but using full
32-bit dirty (literal) words instead of WAH's 31-bit ones, with explicit
"marker" words carrying a 16-bit clean-run count and a 15-bit dirty-word
count rather than relying on each word's own MSB to self-describe its kind.
The wider literal words mean EWAH's compressed form essentially never
exceeds the uncompressed size, and a decoder can skip an entire declared run
of dirty words at once instead of inspecting each one — at the cost of a
narrower (16-bit vs. WAH's 30-bit) clean-run counter per marker.

## Theoretical Foundation

- **Paper**: Sorting improves word-aligned bitmap indexes
- **Authors**: Daniel Lemire, Owen Kaser, and Kamel Aouiche
- **Year**: 2010
- **Venue**: Data & Knowledge Engineering journal; arXiv:0901.3751
- **Core Principle**: The bit stream is a sequence of 32-bit marker words,
  each immediately followed by however many full 32-bit dirty (literal)
  words it declares. A marker packs: bit 0 = clean-run type, bits 1-16 = a
  16-bit clean-word count, bits 17-31 = a 15-bit dirty-word count. A
  marker's own clean run is never materialized as separate words — only
  counted — unlike WAH, where every word (literal or fill) occupies a slot
  in the stream regardless.
- **Note**: The paper itself attributes the underlying scheme to a Wu et al.
  technical report (there called Word-Aligned Bitmap Code, WBC); this is
  the standard citation used for it in the literature. `Union`/`Intersection`
  walk both operands' marker-structured streams directly (`mergeEWAH`,
  O(number of runs)) whenever both are `EWAHBitmap`, assembled via the same
  `appendCleanRun`/`appendDirtyWord` construction helpers used elsewhere —
  mirroring `WAHBitmap`'s own compressed-domain merge fix and avoiding the
  prior O(universe size) decompress-based path. A real bug was found and
  fixed in an earlier version of `splitCleanRunAt` (used when mutating an
  existing clean run mid-stream): it could orphan a marker's trailing dirty
  words outside any marker's own declared `dirtyCount`, causing a later scan
  to misread raw literal bits as a bogus marker and panic; fixed by always
  folding those trailing dirty words into whichever replacement marker ends
  up last.

## Complexity

- **Time**: Similar profile to `WAHBitmap` — `Add/Sequential` is fast
  (appending a dirty word or extending a clean run), while `Add/Random`
  (splitting an existing clean run mid-stream, via `locateBlock` and
  `splitCleanRunAt`) is expensive. `Contains` benefits from marker-declared
  run lengths letting a scan skip ahead across whole dirty-word runs rather
  than inspecting each word's own tag bit. `Union`/`Intersection` are
  O(number of runs) via the compressed-domain merge. `Rank`/`Select` are
  linear scans over the marker/dirty-word stream.
- **Space**: Full 32-bit dirty words mean the compressed form "never (within
  0.1%) generates a bitmap larger than the uncompressed size," per the
  paper — avoiding WAH's up to ~3% worst-case expansion from its wasted MSB
  per literal word. The trade-off is the 16-bit clean-word counter, which
  caps out sooner than WAH's 30-bit fill-length field (the paper quantifies
  this at "no more than 14%" extra words on very long clean runs).

Measured in `pkg/bitmap/README.md`'s benchmarks: `Contains` is the
**fastest of all five implementations** (16.97 ns), since a decoder can skip
whole declared dirty-word runs instead of touching every word. `Add/Random`
(126,022 ns) is still very expensive, though somewhat better than WAH's
(141,718 ns). `Union`/`Intersection` (22,085 ns / 22,984 ns) are close to
WAH's compressed-domain-merge figures, and `Rank`/`Select` (834.00 ns /
1,703 ns) are both faster than WAH's. On space, `EWAHBitmap` wins two of
three distributions — dense-contiguous (1,256 B, the best of all five) and
periodic/structured (12,504 B, also the best) — but loses to `WAHBitmap` on
sparse-scattered data (11,676 B vs. 7,744 B), since its wider run-length
counters cost more per isolated bit than they save there.

## When to Use

Use `EWAHBitmap` for the same "Historical Archive/Cold Storage" case as
[`WAHBitmap`](../wah/README.md): read-mostly, compressed storage under
tight memory budgets. The two are close enough in both space and speed
that the deciding factor is usually wire-format compatibility rather than a
clear performance edge — `EWAHBitmap` has the fastest `Contains` of the
five implementations and wins space on dense/periodic data, while
`WAHBitmap` wins space on sparse-scattered data and has the single fastest
sequential `Add`. Both are poor fits for frequent random-order mutation;
prefer [`DenseBitmap`](../dense/README.md), [`SparseBitmap`](../sparse/README.md),
or the general-purpose [`RoaringBitmap`](../roaring/README.md) instead for
write-heavy workloads.

`EWAHBitmap` exposes its underlying representation via
`Bitvector() bitvector.Bitvector`, per the library's Bitvector Exporter
convention, enabling external static rank-select indexes over the unchanged
word stream — accelerating `Rank` to as low as 40.60 ns (Rank9 index,
versus 834.00 ns default) and `Select` to as low as 153.50 ns (Clark
index, versus 1,703 ns default). Of the five implementations in this
package, only `EWAHBitmap`, [`DenseBitmap`](../dense/README.md), and
[`WAHBitmap`](../wah/README.md) support this acceleration path;
[`SparseBitmap`](../sparse/README.md) and
[`RoaringBitmap`](../roaring/README.md) do not expose `Bitvector()`.
