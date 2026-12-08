# HyperLogLog

The industry-standard cardinality estimator: a register array indexed by part of
each item's hash, updated with the length of the leading run of zeros in the
remaining hash bits, combined via a harmonic mean into a near-optimal estimate
of the number of distinct items seen, using only `O(log log N)`-scale memory
for a stream of `N` items.

## Theoretical Foundation

- **Paper**: "HyperLogLog: the analysis of a near-optimal cardinality estimation algorithm"
- **Authors**: Philippe Flajolet, Éric Fusy, Olivier Gandouet, and Frédéric Meunier
- **Year**: 2007
- **Venue**: AofA 2007, DMTCS proc. AH, pp. 127-146
- **Core Principle**: Hash each item to a (near-)uniform random bit string.
  The top `p` bits select one of `m = 2^p` registers; the position of the
  first 1-bit in the remaining bits (the "run length") is kept in that
  register via a running maximum. `Estimate` combines all `m` registers with
  a bias-corrected harmonic mean (`alpha_m * m^2 / sum(2^-register)`), which
  achieves a relative error of about `1.04 / sqrt(m)` independent of the true
  cardinality. Below `2.5m`, the raw harmonic-mean estimator degrades, so the
  paper falls back to the Linear Counting estimator (`-m * ln(zeros/m)`) over
  the same registers' empty-register count.
- **Note**: This implementation hashes to the full 64-bit space via
  `cardinality.HashUint64`, so the paper's separate large-range correction
  for 32-bit hash saturation is unnecessary and not implemented. Register
  updates must cap the computed run length at `64-p` before adding 1: the low
  `p` bits of the shifted hash are structural zero padding, not real entropy,
  so an all-zero `(64-p)`-bit suffix (guaranteed for item 0 before
  `cardinality.HashUint64` was hardened against its own `x=0` fixed point,
  and possible, if rare, for any item afterward) would otherwise read as a
  run of 65, overflowing `uint64(1)<<65` to 0 and collapsing `Estimate`'s
  harmonic sum to `+Inf` regardless of how many distinct items had actually
  been added. This is tested directly by `TestHyperLogLogZeroItemNoCollapse`.

## Complexity

- **Time**: `New` and `Reset` are O(m). `Add` is O(1) (one hash, one register
  compare-and-store). `Estimate` is O(m): it scans every register to compute
  the harmonic sum and the empty-register count.
- **Space**: O(m), one byte per register, `m = 2^p` with `p` in `[4, 16]`
  (16 to 65536 registers).

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (`p=14`, 16384 registers; see `benchmark_report.html`): `Add` ~17.0 ns/op,
`Estimate` ~48.2 µs/op (the full O(m) register scan dominates), Space 16424
bytes, AAE 175, ARE ~0.0040.

## Parameters

`New(p uint8) (*Sketch, error)`

- **p** (`uint8`): The precision, controlling how many registers the sketch
  uses (`m = 2^p` registers, one byte each). Must be in `[4, 16]`. Raising
  `p` increases memory linearly (one more byte per doubling-adjacent `p`
  step) but reduces the harmonic-mean estimator's relative error (roughly
  `1.04/sqrt(m)`), since more registers means more independent samples to
  average over; lowering `p` shrinks memory but widens the error bound. `p`
  also selects the bias-correction constant `alpha_m` used in `Estimate`.

## When to Use

Use plain `HyperLogLog` when you want the standard harmonic-mean estimator at
its textbook memory footprint (one byte per register) without taking on
`HyperLogLogPlusPlus`'s sparse-mode bookkeeping or its embedded bias-table
dependency - a good default when cardinalities are expected to comfortably
clear the `2.5m` small-range threshold for your chosen `p`. Prefer
`HyperLogLogPlusPlus` instead when cardinalities may spend meaningful time at
low-to-moderate scale, since its sparse representation uses materially less
memory there and its empirical bias correction is tighter through the
mid-range. Prefer `LinearCounting` when the maximum cardinality is small and
known in advance (its memory scales with that bound, not with `log log N`,
but its estimator is simpler and exact-feeling at that scale). Prefer
`AdaptiveCounting` over plain `LogLog` if you want the same register layout
but a built-in small-range correction; prefer `HyperLogLog` itself over both
`LogLog` and `FM_Sketch` whenever lower variance per byte matters, since its
harmonic mean strictly dominates `LogLog`'s arithmetic mean and it needs an
eighth of `FM_Sketch`'s per-bucket memory (one byte versus a full 64-bit
bitmap) for comparable or better accuracy.
