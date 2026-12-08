# LogLog

The direct precursor to `HyperLogLog`: the same register-index-plus-leading-
zero-run scheme, but the estimate combines registers via an arithmetic mean
rather than a harmonic mean, giving a somewhat higher variance in exchange
for a simpler estimator with no small-range special case.

## Theoretical Foundation

- **Paper**: "Loglog Counting of Large Cardinalities"
- **Authors**: Marianne Durand and Philippe Flajolet
- **Year**: 2003
- **Venue**: ESA 2003, LNCS 2832, pp. 605-617
- **Core Principle**: The top `p` hash bits select one of `m = 2^p`
  registers; the leading-zero run length of the remaining bits is kept per
  register via a running maximum, exactly as in `hyperloglog`. `Estimate`
  takes the arithmetic mean of all register values and computes
  `E = alpha_m * m * 2^avg`, using the paper's own asymptotic constant
  `alpha_infinity = 0.39701` in place of the exact per-`m` `alpha_m`, which
  the paper states is usable "without much detectable bias."
- **Note**: The source file's previous "Grounded in" comment cited an
  incorrect title; corrected. This package has no dedicated small-range
  correction of its own - unlike `hyperloglog`'s `2.5m` Linear Counting
  fallback or `adaptive`'s full empty-register-ratio switch, `Estimate` here
  returns 0 only when every register is still untouched, and otherwise
  always applies the raw LogLog formula. It shares the same register
  run-length-capping requirement as `hyperloglog`, `hyperloglogplusplus`,
  and `adaptive`: the low `p` bits of the shifted hash are zero padding, not
  entropy, so an uncapped all-zero suffix would otherwise inflate a
  register's contribution to the arithmetic-mean sum beyond what the real
  entropy supports. This is capped at `64-p` and regression-tested by
  `TestLogLogZeroItemNoCollapse`.

## Complexity

- **Time**: `New` and `Reset` are O(m). `Add` is O(1). `Estimate` is O(m): a
  full register scan to compute the arithmetic mean.
- **Space**: O(m), one byte per register, `m = 2^p`, `p` in `[4, 16]`.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (`p=14`; see `benchmark_report.html`): `Add` ~17.4 ns/op, `Estimate`
~25.6 µs/op, Space 16424 bytes, AAE 292, ARE ~0.0067 - visibly worse than
`HyperLogLog`'s ~0.0040 and `AdaptiveCounting`'s ~0.0040 at the identical
register configuration, consistent with the paper's own claimed standard
error (`1.30/sqrt(m)`) being roughly a quarter higher than `HyperLogLog`'s
(`1.04/sqrt(m)`).

## Parameters

`New(p uint8) (*Sketch, error)`

- **p** (`uint8`): The precision, controlling how many registers the sketch
  uses (`m = 2^p` registers, one byte each). Must be in `[4, 16]`. A higher
  `p` gives more registers to average over, lowering the geometric-mean
  estimator's relative error, at the cost of one more byte of memory per
  register; a lower `p` saves memory but widens the error bound. Unlike
  `HyperLogLog`, there is no small-range correction here, so `p` is the only
  lever available to manage accuracy at any cardinality.

## When to Use

Plain `LogLog` is mainly of historical and pedagogical interest in this
package: `HyperLogLog` supersedes it at the exact same memory footprint and
precision `p`, with strictly lower variance (harmonic mean versus arithmetic
mean) plus a small-range correction this package lacks entirely.
`AdaptiveCounting` is the same register layout with that correction added
back in. Use `LogLog` specifically only as a simplicity baseline (e.g. for
comparison in tests or benchmarks), or when its marginally cheaper
`Estimate` path (no small-range branch) is deliberately wanted - otherwise
prefer `HyperLogLog` or `AdaptiveCounting` for production cardinality
estimation at the same `p`.
