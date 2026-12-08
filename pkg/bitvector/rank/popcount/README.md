# Popcount

A two-level rank directory that leans on the CPU's hardware popcount
instruction instead of a precomputed lookup table: superblock and block
counts are precomputed as in [`classic`](../classic), but the final
partial-block remainder is counted directly via
`Bitvector.OnesInRange` rather than looked up.

Like every `Rank` implementation in this package, Popcount builds its
directory once in `New()` from the backing `bitvector.Bitvector` and never
re-derives it afterward. Mutating that bitvector after construction
(directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated
return value is reassigned elsewhere) leaves `Rank()` silently returning
stale results. See the [parent README](../README.md) for the full hazard
note - it applies identically here.

## Theoretical Foundation

- **Paper**: Practical Implementation of Rank and Select Queries
- **Authors**: Rodrigo González, Szymon Grabowski, Veli Mäkinen, and
  Gonzalo Navarro
- **Year**: 2005
- **Core Principle**: Use a two-level superblock/block directory (`rs` for
  absolute counts per superblock of size `s = b * log(N)`, `rb` for counts
  relative to the superblock of size `b = log(N)/2`), the same layout
  [`classic`](../classic) uses, but count the final partial block's bits
  directly with a hardware popcount instruction instead of consulting a
  precomputed permutation table. The paper recommends word-aligned
  relative counts (rather than exactly `log(N)`-bit packed ones) so that a
  block's count never straddles a word boundary, which is what lets
  `rb`'s `uint16` entries be read with a single, simple access.
- **Note**: This same paper also backs [`interleaved`](../interleaved),
  which applies its word-alignment recommendation to a coarser,
  interleaved packing of four block counts per word rather than Popcount's
  one-`uint16`-per-block layout.

## Complexity

- **Time**: $O(1)$. A `Rank` call does a superblock lookup, a block
  lookup, and one hardware popcount (`OnesInRange`) over the remaining
  bits of the current block (at most `b` bits).
- **Space**: $O(N)$. The block directory (`rb`, 2 bytes per block of `b`
  bits) scales linearly with the bitvector size.

## When to Use

Popcount is a strong general-purpose default among the two-level,
linear-space structures in this package: in the measured benchmarks it is
the second-fastest implementation overall, behind only
[`rank9`](../rank9) (see the [parent README's benchmark
table](../README.md#benchmarks-1m-bits)), since replacing
[`classic`](../classic)'s lookup-table indirection with a direct hardware
popcount removes a cache-unfriendly table access from the hot path. If
space matters more than this particular speed/simplicity balance, prefer
[`poppy`](../poppy) (~3.2% overhead) or
[`interleaved`](../interleaved) (~12.5% overhead) instead, both of which
avoid Popcount's linear-in-`N` directory.
