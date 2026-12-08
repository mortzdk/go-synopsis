# HyperBitBit

`HyperBitBit64`: an extremely fast, constant-space cardinality estimator that
packs its entire state into two 64-bit words plus a small threshold counter -
no configurable precision parameter, no register array, just two machine
words - trading materially higher variance for a fixed, tiny memory footprint.

## Theoretical Foundation

- **Paper**: "Bit-array-based alternatives to HyperLogLog"
- **Authors**: Svante Janson, Jérémie Lumbroso, and Robert Sedgewick
- **Year**: 2025 (journal) / 2024 (conference version, AofA 2024, DOI 10.4230/LIPIcs.AofA.2024.5)
- **Venue**: Theoretical Computer Science, Vol. 1054, Article 115450
- **Core Principle**: Algorithm 2 (`HyperBitBit64`) maintains two 64-bit
  sketches (`M = 64`, one machine word each). The low 6 bits of each item's
  hash select a bit position shared by both sketches; the remaining bits'
  run of trailing 1-bits, `r`, is compared against a threshold `T`: if
  `r >= T`, the bit is set in the primary sketch; if `r >= T+4`, it is also
  set in the secondary sketch. Once the primary sketch is more than 97% full
  (62 of 64 bits), it is replaced by the secondary sketch, the secondary is
  cleared, and `T` increases by 4. `Estimate` reads `2^T * M * ln(1/beta)`,
  where `beta` is the fraction of still-zero bits in the primary sketch.
- **Note**: The paper's own published Algorithm 2 code listing uses a strict
  `r(x) > T` comparison, but this contradicts the paper's own prose ("we
  start by selecting all items with at least T trailing 1s... each item is
  selected with probability `2^-T`", i.e. `r(x) >= T`) and its own later
  Appendix B code listing, which correctly uses `>=`. This implementation
  uses `>=`, confirmed empirically: the literal `>` halves the true per-item
  selection probability the closed-form estimate assumes, producing a
  systematic ~40-50% underestimate at every scale tested; `>=` eliminates
  this bias, centering within a few percent of the true count, consistent
  with the paper's own claimed ~18.5% relative standard error for `M=64`.

## Complexity

- **Time**: `New` is O(1). `Add` is O(1): two bit tests/sets plus an
  amortized-O(1) threshold-bump (a popcount check and, rarely, resetting the
  primary sketch from the secondary). `Estimate` is O(1): a single popcount
  (`bits.OnesCount64`) and a logarithm.
- **Space**: O(1), a fixed ~24 bytes (two `uint64` sketches plus a `uint8`
  threshold, with padding) - the only estimator in this package whose memory
  does not depend on a precision parameter or on cardinality at all.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (see `benchmark_report.html`): `Add` ~16.2 ns/op, `Estimate` ~94.8 ns/op,
Space a constant 24 bytes at every tier, AAE 5192, ARE ~0.120 - markedly
higher relative error than the register-based siblings at comparable scale,
consistent with the paper's own stated standard error for a single `M=64`
sketch.

## When to Use

Choose `HyperBitBit` when memory must be hard-capped at a small constant
(tens of bytes) regardless of how large the stream grows, and a double-digit
percentage relative error is acceptable - the sharpest size/accuracy
trade-off in this package. Prefer `HyperLogLog`, `HyperLogLogPlusPlus`, or
`AdaptiveCounting` whenever a configurable precision `p` giving sub-1%
relative error is affordable, since all three still use only a few KB at
reasonable `p`. Prefer `LinearCounting` if the maximum cardinality is small
and bounded and an even simpler bitmap-based estimator suffices. Unlike
`MinCount`, which offers a tunable size/accuracy knob via its `k` parameter
at `O(k)` space, `HyperBitBit`'s footprint is fixed and not configurable at
all - pick it specifically when that fixed footprint, not a tunable one, is
the requirement.
