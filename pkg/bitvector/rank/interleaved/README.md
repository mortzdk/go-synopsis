# Interleaved

A coarser-grained relative of [`rank9`](../rank9): absolute superblock
counts and word-aligned relative block counts are interleaved into
adjacent 64-bit words, trading some of Rank9's speed for roughly half its
space overhead.

Like every `Rank` implementation in this package, Interleaved builds its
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
- **Core Principle**: Split the bitvector into 1024-bit superblocks, each
  further divided into four 256-bit blocks. Store the superblock's
  absolute count in one 64-bit word, and the four blocks' relative counts
  - each word-aligned to 16 bits, per the paper's recommendation that
  relative counts stay on word boundaries rather than being packed to
  exactly `log(N)` bits - interleaved into the very next 64-bit word. A
  `Rank` query therefore reads the same two adjacent words `rank9` does,
  but at a coarser granularity (four 256-bit sub-blocks per superblock,
  each counted in a full 16-bit field) rather than `rank9`'s seven 64-bit
  sub-blocks packed into tight 9-bit fields.
- **Note**: This same paper also backs [`popcount`](../popcount), which
  applies its word-alignment recommendation at the single-block level
  rather than this package's four-block interleaved packing.

## Complexity

- **Time**: $O(1)$. A `Rank` call reads two adjacent 64-bit words (the
  absolute superblock count and the packed relative-count word) plus one
  `OnesInRange` scan over the remaining bits of the current 256-bit block
  (at most 255 bits).
- **Space**: ~12.5% overhead over the raw bitvector size (two 64-bit
  words of directory per 1024-bit superblock) - half of
  [`rank9`](../rank9)'s ~25%.

## When to Use

Use Interleaved when [`rank9`](../rank9)'s ~25% space overhead is too
much but a dedicated `O(1)` structure built on the same two-word
interleaving idea is still wanted: it halves Rank9's space cost at a
real but modest cost in measured throughput (see the [parent README's
benchmark table](../README.md#benchmarks-1m-bits)), largely because its
coarser 256-bit sub-blocks mean a larger average final-remainder scan than
Rank9's 64-bit sub-blocks. If space matters more than this balance,
[`poppy`](../poppy) goes further still, down to ~3.2% overhead, at a
comparable per-query cost in the measured benchmarks; if raw speed is the
priority, prefer [`rank9`](../rank9) directly.
