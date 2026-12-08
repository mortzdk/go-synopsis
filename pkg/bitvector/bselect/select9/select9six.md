# Select9Six

A faithful, six-tier reproduction of the select9 paper's actual secondary
inventory, kept side-by-side with [`Select9`](README.md)'s own simplified
two-tier adaptation purely for experimental comparison. It is not wired into
the `bselect` factory or `Select9`'s own type - it exists to measure, at
various densities, how much secondary-index space the paper's full packed
tier scheme saves over `Select9`'s simpler flat array, and at what latency
cost.

## Theoretical Foundation

- **Paper**: *Broadword Implementation of Rank/Select Queries*
- **Author**: Sebastiano Vigna
- **Year**: 2008 (WEA); author-revised 2023
- **Venue**: Workshop on Experimental Algorithms (WEA) 2008
- **Core Principle**: The same Section 5 "select9" construction `Select9`
  draws on, but reproduced here with the paper's actual six density-dependent
  secondary-inventory tiers (derived from a quantity `s` approximating the
  number of secondary-storage words available per block at a fixed
  allocation ratio), instead of `Select9`'s two:
  1. span `< 8` words ("`s<2`"): no secondary data, direct broadword scan.
  2. span `< 64` words ("`s<16`"): an 8-lane single-level packed `uint16`
     cumulative-count index (2 words) narrows the scan to one of 8
     sub-ranges.
  3. span `< 512` words ("`s<128`"): a two-level 8x8-lane packed `uint16`
     index (18 words - matching the paper's own count exactly) narrows the
     scan to one of 64 sub-ranges.
  4. span `< 1024` words ("`s<256`"): every one's offset relative to the
     block start stored explicitly as a `uint16` (fits exactly, since the
     largest possible offset below this span is `65535`).
  5. span `< 2048` words ("`s<512`"): same as tier 4, but as a `uint32`.
  6. span `>= 2048` words (otherwise): every one's absolute bit position
     stored explicitly as a `uint64` - the same encoding `Select9`'s two-tier
     scheme uses unconditionally above its own, much lower, threshold.
- **Note**: `pkg/bitvector/bselect/select9/select9six.go`'s `Select9Six`
  shares the identical primary inventory construction as `Select9` (a
  separate copy, `buildPrimaryInventorySix`, so this file never touches
  `Select9`'s own fields or constructor) and approximates the paper's `s`
  directly from a block's word span `W` via `s ~= W/alpha` (`alpha=4`, the
  same quantity `Select9`'s own `secondaryWordSpanThreshold` already
  measures), rather than reconstructing the paper's nested-division `s`
  bit-for-bit - equivalent up to rounding at the exact tier boundaries. Its
  packed-index tiers (`small`/`medium`) are located via `findSegment`, a
  linear scan of the (at most 8) lane boundaries, rather than a second
  broadword trick, since `fanOut=8` is small enough that this costs no more
  than a handful of comparisons.

## Complexity

- **Time**: `Select` is `O(1)` - the same worst-case guarantee as `Select9`,
  "four cache misses" per the paper, though with a larger constant factor
  from the packed-tier lookups (`findSegment` plus a bounded `<=8`-word
  broadword scan) versus `Select9`'s single array index.
- **Space**: `O(N)`, asymptotically the same bound as `Select9`, but with a
  materially smaller constant on sparse bitmaps: tiers 2 and 3 store packed
  `uint16` cumulative counts (2 or 18 words per block) instead of one
  `uint64` per one-bit, and even tiers 4-6 use narrower `uint16`/`uint32`
  offsets where the span allows, only falling back to `Select9`'s own
  full-`uint64`-per-one encoding (tier 6) for the sparsest blocks.

## When to Use

Use `Select9Six` over `Select9` when the bitmap is sparse enough that
`Select9`'s flat full-`uint64`-per-one secondary index becomes the dominant
space cost, and a real (but bounded) latency increase is an acceptable
trade. Per `papers/REFERENCES.md`'s Vigna entry and `tasks/todo.md`
(`BenchmarkSelect9TierComparisonDensitySweep`, measured on a 20M-bit
universe - a different, larger bitmap than the 1M-bit table in
[`../README.md`](../README.md), so these numbers are not directly comparable
to that table's): at 10% one-density, `Select9Six` used **~24x less**
secondary-index space than `Select9` (0.27x vs. 6.64x the raw bitmap's own
bytes) at a **~2.2x higher** per-`Select` time cost (461ns vs. 210ns); at 1%
density the gap narrowed to ~3.6x less space for ~15% more time; by
0.1%-0.01% density both variants converge to nearly identical space and
time, since almost every block falls back to the same absolute-position
encoding either way. Prefer `Select9` instead when the bitmap is dense enough
that few or no blocks cross either variant's secondary-index threshold, or
when the simpler two-tier implementation's lower risk profile matters more
than the space savings - `Select9Six` is currently kept isolated from the
`bselect` factory specifically because it has not been promoted to
general-purpose production use (see `tasks/todo.md` for the full
recommendation).
