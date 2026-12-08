# Clark

A constant-time select index built from a multi-level sampled directory: it
trades `O(N)` auxiliary space for worst-case `O(1)` `Select` queries by
sampling absolute one-bit positions at a coarse interval and then resolving
the remainder of each query through a progressively finer (and, for
sufficiently dense runs, fully explicit) secondary structure.

## Theoretical Foundation

- **Paper**: *Compact Pat Trees* (PhD thesis)
- **Author**: David Richard Clark
- **Year**: 1996
- **Venue**: University of Waterloo
- **Core Principle**: Theorem 2.2 shows that select can be answered in
  constant time by sampling the position of every `L1Step`-th one-bit into a
  primary directory (`L1Step = 1024` here), then, within each sampled range,
  storing either (a) explicit absolute positions when the range spans more
  than `MaxSpan` bits (`2^16` here) - the "sparse" case - or (b) relative
  offsets recorded every `L2Step` bits (`L2Step = 64` here) within the range -
  the "dense" case - followed by a short, bounded broadword scan to pin down
  the exact bit.
- **Note**: `New` (`pkg/bitvector/bselect/clark/clark.go`) builds the
  directory in a single upfront pass: it first materializes every one-bit's
  absolute position via `broadword.Select64` on the backing bitvector's
  64-bit words, then partitions the resulting list into `L1Step`-sized blocks
  and classifies each block sparse or dense by its bit span. A dense block's
  final bit lookup still falls back to a bounded linear scan (via
  `bitvector.OnesInRange`/`Uint64` plus `broadword.Select64`) from the nearest
  `L2Step` checkpoint, which is what keeps dense blocks' space small (`uint16`
  relative offsets) at the cost of that short scan, whereas sparse blocks pay
  one full `uint64` per one-bit for an unconditional array lookup.

## Complexity

- **Time**: `Select` is `O(1)`.
- **Space**: `O(N)` - a primary directory of `N/L1Step` absolute positions,
  plus a per-block sparse/dense flag bitvector, plus either explicit `uint64`
  positions (sparse blocks) or `uint16` relative offsets sampled every
  `L2Step` bits (dense blocks).

## When to Use

Use `Clark` when a flat, allocation-light directory with no tiered packed
indexes (unlike `Select9`/`Select9Six`) or entropy coding (unlike `RRR`) is
preferred, and `O(1)` latency independent of density still matters more than
minimizing space (unlike `Sparse`). Per the parent package's benchmark table
(1M bits, 10% one-density), `Clark` measured slower than both `Select9`
(343.2ns) and `RRR` (350.1ns) at 451.9ns per `Select`, while still comfortably
beating `Sparse` (687.5ns) and `BinarySearch` (2,024ns) - see
[`../README.md`](../README.md) for the full table and the caveat that these
numbers reflect one specific density and may not generalize to every
workload. Its `Space()` in that same benchmark run (5,872 bytes) is far
smaller than `Select9`'s post-secondary-index footprint (888,448 bytes) at
that density, making `Clark` a reasonable middle ground when both latency and
space matter and neither `RRR`'s entropy coding nor `Sparse`'s Elias-Fano
encoding fit the access pattern.
