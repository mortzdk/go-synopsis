# Poppy

A three-level rank directory that trades a small amount of extra arithmetic
per query for the most space-efficient `O(1)` rank structure in this
package family: roughly 3.2% overhead over the raw bitvector, an order of
magnitude less than the ~25%/~12.5% fixed overhead of
[`rank9`](../rank9)/[`interleaved`](../interleaved).

Like every `Rank` implementation in this package, Poppy builds its directory
once in `New()` from the backing `bitvector.Bitvector` and never re-derives
it afterward. Mutating that bitvector after construction (directly, or via
a `SetRange`/`SetUint*` call whose possibly-reallocated return value is
reassigned elsewhere) leaves `Rank()` silently returning stale results. See
the [parent README](../README.md) for the full hazard note - it applies
identically here.

## Theoretical Foundation

- **Paper**: Space-Efficient, High-Performance Rank & Select Structures on
  Uncompressed Bit Sequences
- **Authors**: Dong Zhou, David G. Andersen, and Michael Kaminsky
- **Year**: 2013
- **Venue**: SEA 2013 (12th International Symposium on Experimental
  Algorithms)
- **Core Principle**: A three-level directory over the bitvector. An `l0`
  array holds one 64-bit absolute count per `2^32`-bit upper block. An
  interleaved `l1l2` array holds one 64-bit word per 2048-bit lower block,
  packing a 32-bit L1 count (cumulative within the current upper block)
  together with three 10-bit L2 counts - the raw, non-cumulative popcount of
  each of the first three 512-bit basic blocks inside that lower block. The
  fourth basic block's count is never stored; it is recovered on demand via
  a direct `OnesInRange` scan over the backing bitvector. The interleaving
  of L1 and L2 counts into a single word is the same packing technique
  Vigna's `rank9` uses, which this paper explicitly credits and reuses at a
  coarser granularity to drive the space overhead down from `rank9`'s ~25%
  to ~3.2%.
- **Note**: This is the paper's actual design (its "Optimization II", Fig.
  4), not the naive strawman of one full 64-bit absolute counter per
  512-bit basic block (which the paper itself rejects for its ~12.5%
  overhead). Measured space overhead at `n` = 1,000,000 bits: 3.19%,
  matching the paper's claimed ~3.1-3.2%.

## Complexity

- **Time**: $O(1)$. A `Rank` call does two directory lookups (`l0`, `l1l2`)
  plus at most one `OnesInRange` scan over the remaining bits of the target
  basic block (at most 511 bits, including any unstored fourth sub-block).
- **Space**: ~3.2% overhead over the raw bitvector size (measured 3.19% at
  `n` = 1,000,000 bits).

## When to Use

Use Poppy when `O(1)` rank queries are required but space is the primary
constraint - it is the most space-efficient constant-time structure in this
package by a wide margin, at roughly 1/8th the overhead of
[`rank9`](../rank9) (~25%) and about a quarter of
[`interleaved`](../interleaved) (~12.5%), while still answering queries
faster than [`classic`](../classic), [`rrr`](../rrr), and
[`ef`](../ef) in the measured benchmarks (see the [parent README's
benchmark table](../README.md#benchmarks-1m-bits)). If raw throughput
matters more than the extra space, prefer `rank9`. If the bitvector is
known to be sparse, [`ef`](../ef) can beat Poppy's space further still, at
the cost of `ef`'s data-dependent worst case.
