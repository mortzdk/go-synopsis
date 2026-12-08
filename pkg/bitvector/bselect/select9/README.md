# Select9

A two-level directory select implementation: a primary inventory samples the
absolute position of every 512th one-bit, bounding the fallback linear scan
to at most 512 ones; a secondary inventory then adds, for blocks sparse
enough that the scan would otherwise be slow, an explicit flat array of every
one-bit's absolute position, turning those blocks' `Select` into a single
array index regardless of how sparse the bitvector is.

## Theoretical Foundation

- **Paper**: *Broadword Implementation of Rank/Select Queries*
- **Author**: Sebastiano Vigna
- **Year**: 2008 (WEA); author-revised 2023
- **Venue**: Workshop on Experimental Algorithms (WEA) 2008
- **Core Principle**: Section 5's "select9" construction answers select in
  worst-case `O(1)` ("four cache misses") via two inventories: a primary
  inventory recording the position of one bit out of every `d*sqrt(d)` ones
  (`d=64`, giving 512 in the paper's own worked example), and a secondary
  inventory that adaptively encodes the ones *within* each primary block
  using six density-dependent tiers, so that no block - however sparse -
  requires scanning more than a small, bounded number of words.
- **Note**: This package's `Select9` type (`select9.go`) uses the paper's
  primary inventory exactly (a fixed step of 512, forgoing the paper's
  `sqrt(sqrt(N))`-adaptive sizing as a reasonable simplification, since 512
  is also the paper's own settled practical value), but its secondary
  inventory is a deliberately **simplified two-tier adaptation**, not a
  byte-for-byte reproduction of the paper's six tiers: a block's span is
  either below `secondaryWordSpanThreshold` (default `32` words, chosen via
  `BenchmarkSelect9ThresholdSweep` - no secondary data, fall back to the
  broadword linear scan) or at/above it (every one's absolute position
  stored explicitly as a `uint64` in a flat array). This is a simpler, lower
  implementation-risk design than the paper's own packed multi-tier
  encoding, at the cost of one full `uint64` per one-bit for every block
  above the threshold rather than the paper's more compact packed counts and
  narrower offsets. See [`select9six.md`](select9six.md) in this same
  directory for `Select9Six`, a faithful reproduction of the paper's actual
  six-tier scheme kept side-by-side for comparison.

## Complexity

- **Time**: `Select` is `O(1)` - the primary inventory bounds any fallback
  scan to at most `step` (512) ones, and the secondary inventory resolves
  blocks above `secondaryWordSpanThreshold` in a single array lookup.
- **Space**: `O(N)` - one `uint64` per sampled primary position (`N/512` of
  them), plus one `uint64` per one-bit in every block whose span crossed the
  secondary threshold. This can grow substantially on sparse bitmaps, since
  every qualifying block pays a full `uint64` per one rather than a packed
  encoding; see the `Benchmarks` section of [`../README.md`](../README.md)
  for a concrete figure (888,448 bytes at 10% one-density on a 1M-bit
  bitmap).

## When to Use

Use `Select9` as the general-purpose, flat-directory, constant-time select
implementation in this package: per the parent package's benchmark table (1M
bits, 10% one-density), it was the fastest measured implementation at 343.2ns
per `Select` (`~2.91M` ops/sec), narrowly ahead of `RRR` (350.1ns, "close
enough here to be a near-tie" per [`../README.md`](../README.md)) and ahead
of `Clark` (451.9ns), `Sparse` (687.5ns), and `BinarySearch` (2,024ns). Its
tradeoff is space: at the same density its `Space()` (888,448 bytes) is far
larger than `Clark`'s (5,872 bytes) in that same benchmark run, since the
secondary index stores one full `uint64` per sparse one-bit rather than a
compact encoding. Prefer `RRR` or `Sparse` instead when that space cost
matters more than `Select9`'s small latency edge, or `Select9Six` (see
[`select9six.md`](select9six.md)) specifically when the bitmap is sparse
enough that the packed six-tier secondary index's space savings are worth a
roughly 2x latency cost.
