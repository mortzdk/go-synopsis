# Classic

The foundational two-level rank directory: a superblock/block layout
combined with a full lookup table of every possible block bit-pattern, so
that an in-block rank never needs a popcount instruction - just an array
index. It trades a sizeable, largely fixed-size lookup table (and a
linear-in-`N` block directory) for `O(1)` queries built entirely out of
table lookups.

Like every `Rank` implementation in this package, Classic builds its
directory once in `New()` from the backing `bitvector.Bitvector` and never
re-derives it afterward. Mutating that bitvector after construction
(directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated
return value is reassigned elsewhere) leaves `Rank()` silently returning
stale results. See the [parent README](../README.md) for the full hazard
note - it applies identically here.

## Theoretical Foundation

- **Paper**: Succinct Static Data Structures (PhD thesis)
- **Authors**: Guy Joseph Jacobson
- **Year**: 1988
- **Venue**: Carnegie Mellon University
- **Core Principle**: Split the bitvector into blocks of size `b =
  log(N)/2` and superblocks of size `s = b * log(N)`. A superblock
  directory (`rs`) stores the absolute rank at the start of each
  superblock; a block directory (`rb`) stores the rank relative to its
  superblock's start. The rank of any partial, final block is then looked
  up directly from a precomputed table (`rp`) indexed by the block's raw
  `b`-bit value and the number of bits of it to count - one array read, no
  popcount needed at all. This full-table approach, enumerating the rank of
  every one of the `2^b` possible block patterns at every prefix length, is
  the starting point from which the later two-level structures in this
  package ([`popcount`](../popcount), [`interleaved`](../interleaved))
  diverge by replacing the table with a hardware popcount instruction.
- **Note**: This implementation caps `b` at 16 to keep the `rp` table's
  size (`2^b * (b+1)` bytes) bounded regardless of `N`, rather than letting
  it grow with `log(N)/2` indefinitely.

## Complexity

- **Time**: $O(1)$. A `Rank` call does a superblock lookup, a block
  lookup, and one `rp` table read for the final partial block.
- **Space**: $O(N)$. The block directory (`rb`, 2 bytes per block of `b`
  bits) scales linearly with the bitvector size since `b` is capped at 16;
  the `rp` lookup table itself is bounded (at most `2^16 * 17` bytes) but
  the block directory dominates for large `N`.

## When to Use

Classic is primarily of historical and pedagogical interest within this
package - it is the original two-level rank construction the field is
built on. In the measured benchmarks it trails
[`rank9`](../rank9), [`popcount`](../popcount), [`poppy`](../poppy), and
[`interleaved`](../interleaved) (see the [parent README's benchmark
table](../README.md#benchmarks-1m-bits)), since a table lookup gains
nothing over a hardware popcount instruction on modern CPUs while still
paying a comparable, linear `O(N)` space cost. Prefer
[`popcount`](../popcount) for the same two-level design without the fixed
table, or [`rank9`](../rank9)/[`poppy`](../poppy) when either raw speed or
space efficiency matters more.
