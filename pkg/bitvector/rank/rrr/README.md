# RRR

An entropy-compressed rank structure: instead of storing raw bits (or raw
counts) per block, each block is replaced by a `(class, offset)` pair -
its popcount and its combinatorial rank among all blocks of that popcount -
so the representation's size tracks the bitvector's actual information
content (its zero-order empirical entropy `H0`) rather than its raw bit
length.

Like every `Rank` implementation in this package, RRR builds its directory
once in `New()` from the backing `bitvector.Bitvector` and never re-derives
it afterward. Mutating that bitvector after construction (directly, or via
a `SetRange`/`SetUint*` call whose possibly-reallocated return value is
reassigned elsewhere) leaves `Rank()` silently returning stale results. See
the [parent README](../README.md) for the full hazard note - it applies
identically here.

## Theoretical Foundation

- **Paper**: Succinct Indexable Dictionaries with Applications to Encoding
  k-ary Trees, Prefix Sums and Multisets
- **Authors**: Rajeev Raman, Venkatesh Raman, and S. Srinivasa Rao
- **Year**: 2002 (SODA); extended arXiv version
- **Venue**: SODA 2002 / arXiv:0705.0552
- **Core Principle**: Partition the bitvector into fixed-size blocks (15
  bits here). Store each block as a `class` (its popcount, 4 bits for a
  15-bit block) and an `offset` - its rank among all `2^15` possible blocks
  that share that same class, computed via the standard combinatorial
  number system over binomial coefficients. Since most blocks have a class
  near the block's expected density, `log2(C(15, class))` bits typically
  encode far less than the 15 raw bits it replaces, so the aggregate size
  approaches `N * H0` rather than `N`. A superblock directory, one entry
  per 32 blocks, stores the absolute rank at each superblock boundary so a
  `Rank` query only has to sum `classes` over at most 32 blocks before
  decoding the one partial block it lands in.
- **Note**: `BlockSize = 15` is the standard practical choice noted in the
  paper's follow-on literature, since it keeps each block's combinatorial
  offset within 16 bits (`uint16`).

## Complexity

- **Time**: $O(1)$. A `Rank` call sums at most 32 per-block `class` bytes
  within a superblock, then decodes one block's offset back into its raw
  15-bit pattern (an `O(15)` loop) and popcount-masks the partial
  remainder.
- **Space**: `H0` - approaches the zero-order empirical entropy of the
  bitvector rather than a fixed fraction of `N`, so it compresses further
  than any fixed-overhead structure in this package on skewed (very sparse
  or very dense) data.

## When to Use

Use RRR when the bitvector's bit density is skewed (far from 50% ones) and
its *compressed* size matters more than peak throughput - it is the only
structure in this package whose space scales with the data's actual
entropy rather than a fixed overhead or `N` itself. It pays for that with
somewhat higher query latency than the other `O(1)` structures in the
measured benchmarks (see the [parent README's benchmark
table](../README.md#benchmarks-1m-bits)), due to its per-superblock class
scan and offset-decoding loop. For a uniformly dense bitvector where
entropy compression buys nothing, prefer [`rank9`](../rank9) or
[`poppy`](../poppy) instead; for very sparse bitvectors specifically,
compare against [`ef`](../ef), which targets sparsity directly rather than
general entropy.
