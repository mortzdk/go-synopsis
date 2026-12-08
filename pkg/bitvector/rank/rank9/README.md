# Rank9

Vigna's interleaved rank directory: the fastest `O(1)` rank structure in
this package, achieved by packing both the absolute and relative counts a
query needs into two adjacent 64-bit words, so a `Rank` call touches as
little memory as possible at the cost of a fixed ~25% space overhead.

Like every `Rank` implementation in this package, Rank9 builds its
directory once in `New()` from the backing `bitvector.Bitvector` and never
re-derives it afterward. Mutating that bitvector after construction
(directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated
return value is reassigned elsewhere) leaves `Rank()` silently returning
stale results. See the [parent README](../README.md) for the full hazard
note - it applies identically here.

## Theoretical Foundation

- **Paper**: Broadword Implementation of Rank/Select Queries
- **Authors**: Sebastiano Vigna
- **Year**: 2008 (WEA); author-revised 2023
- **Venue**: WEA 2008 (7th International Workshop on Experimental
  Algorithms)
- **Core Principle**: Split the bitvector into 512-bit basic blocks (8
  64-bit words). For each block, store an absolute count (the rank at the
  block's start) and, interleaved in the very next word, seven 9-bit
  relative counts - one per intermediate word boundary within the block -
  packed via bit-shifting into a single 64-bit word
  (`count[pos+1] |= (c - count[pos]) << (63 - 9*j)`). A `Rank` query then
  needs only two consecutive memory reads (the absolute count and the
  packed relative-count word) plus one popcount over the remaining partial
  word, rather than walking a separate, non-adjacent directory level.
- **Note**: This interleaving technique - packing a coarse absolute count
  next to its fine-grained relative counts in the adjacent word - is the
  same trick [`poppy`](../poppy) reuses (and this paper is explicitly
  credited for) at a coarser granularity to push space down further, at
  some cost to speed.

## Complexity

- **Time**: $O(1)$. A `Rank` call reads two adjacent 64-bit words (the
  absolute count and the packed relative-count word) plus one popcount
  over at most 63 remaining bits in the current word.
- **Space**: ~25% overhead over the raw bitvector size (two 64-bit words
  of directory per 512-bit basic block).

## When to Use

Use Rank9 when raw query throughput is the priority and a ~25% space
overhead is acceptable - it is, measured, the fastest implementation in
this package (see the [parent README's benchmark
table](../README.md#benchmarks-1m-bits)), consistently leading across
repeated runs. If space matters more than peak speed, prefer
[`interleaved`](../interleaved) (~12.5% overhead, a coarser variant of the
same idea) or [`poppy`](../poppy) (~3.2% overhead, the most space-efficient
`O(1)` structure here) - both trade some of Rank9's speed for
substantially less memory.
