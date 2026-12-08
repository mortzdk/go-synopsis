# RRR

An entropy-compressed select index: instead of storing bit positions
directly, each small block of the bitvector is encoded as a `(class,
offset)` pair - the block's popcount plus its combinatorial rank among all
blocks sharing that popcount - so the index's size approaches the bitvector's
zero-order entropy (`H0`) rather than scaling with the raw bit count, while
still answering `Select` in constant time.

## Theoretical Foundation

- **Paper**: *Succinct Indexable Dictionaries with Applications to Encoding
  k-ary Trees, Prefix Sums and Multisets*
- **Authors**: Rajeev Raman, Venkatesh Raman, and S. Srinivasa Rao
- **Year**: 2002 (SODA); extended arXiv version
- **Venue**: ACM-SIAM Symposium on Discrete Algorithms (SODA) 2002
- **Core Principle**: Partition the bitvector into fixed-size blocks and
  store each block as a `(class, offset)` pair via the standard combinatorial
  number system: `class` is the block's popcount (`log2(BlockSize+1)` bits),
  and `offset` is the block's rank among all `C(BlockSize, class)` possible
  blocks of that popcount (`ceil(log2(C(BlockSize, class)))` bits, which is
  small when `class` is near `0` or `BlockSize`). A super-block layer of
  absolute rank values on top lets both `Rank` and `Select` resolve in
  constant time without decoding every intervening block.
- **Note**: `pkg/bitvector/bselect/rrr/rrr.go` fixes `BlockSize = 15` (the
  "standard practical choice" that keeps each block's offset within 16 bits)
  and `SuperStep = 32` blocks per superblock. `Select` binary-searches the
  superblock array (`sb`), then linear-scans classes within that superblock
  to find the target block, then calls `selectBit`, which fuses the
  combinatorial-number-system decode with the position search directly
  (rather than materializing the full `BlockSize`-bit block value via
  `decodeOffset` and re-scanning it) - see the `selectBit` doc comment in the
  source for the exact MSB-to-LSB walk this fusion relies on. A `[16][16]`
  binomial-coefficient table (`binom`) computed once in `init()` backs both
  `computeOffset`/`decodeOffset` and `selectBit`.

## Complexity

- **Time**: `Select` is `O(1)` (binary search over superblocks is `O(log
  (N/BlockSize/SuperStep))`, amortized against a bounded `SuperStep`-sized
  linear scan and a single `O(BlockSize)` combinatorial decode - both
  constant since `BlockSize` and `SuperStep` are fixed constants).
- **Space**: `H0` (zero-order empirical entropy) - a `uint8` class and a
  `uint16` offset per `BlockSize`-bit block, which shrinks as a block's
  popcount moves away from `BlockSize/2`, plus a `uint64` per superblock and
  the fixed `16x16` binomial table.

## When to Use

Use `RRR` when the bitvector's one-density is uneven enough (locally sparse
or locally dense in different regions) that entropy coding meaningfully
shrinks the index, without wanting to give up `Select9`/`Clark`-class
constant-time latency. Per the parent package's benchmark table (1M bits,
10% one-density), `RRR` measured essentially tied with `Select9` - 350.1ns vs.
343.2ns per `Select`, "close enough here to be a near-tie" per
[`../README.md`](../README.md) - while using substantially less space than
`Select9`'s post-secondary-index footprint at that density (888,448 bytes),
and less than `Clark`'s simpler directory in cases where the bitvector's
block-level entropy is low. Prefer `Sparse` instead when the bitvector is
uniformly very sparse and minimal space matters more than `RRR`'s per-block
combinatorial decode cost.
