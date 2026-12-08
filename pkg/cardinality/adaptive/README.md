# AdaptiveCounting

A hybrid cardinality estimator that reuses `LogLog`-style registers but picks
between the Linear Counting estimator and the LogLog estimator at query time,
based on how many registers are still empty - minimizing estimation error
across both small and large cardinalities without needing to know in advance
which regime the stream is in.

## Theoretical Foundation

- **Paper**: "Fast and Accurate Traffic Matrix Measurement Using Adaptive Cardinality Counting"
- **Authors**: Min Cai, Jianping Pan, Yu-Kwong Kwok, and Kai Hwang
- **Year**: 2005
- **Venue**: MineNet '05 (ACM SIGCOMM workshop on Mining Network Data), pp. 205-206
- **Core Principle**: Use the same register layout as `LogLog` - the top `p`
  hash bits index one of `m = 2^p` registers, updated with the leading-zero
  run length of the remaining bits via a running maximum. At `Estimate` time,
  compute the empty-register ratio `beta = zeros/m` and switch estimators:
  if `beta >= beta0` (the paper's threshold, `~0.0512`), use the Linear
  Counting estimator over the same registers' zero count (more accurate when
  many registers are still untouched, i.e. small cardinality); otherwise use
  the Durand-Flajolet LogLog estimator (`alpha_m * m * 2^avg`, with
  `alpha_m = 0.39701`), which is more accurate once most registers have been
  hit at least once.
- **Note**: The source file's previous "Grounded in" comment cited a
  non-existent paper title; corrected to match this entry. Register updates
  share the exact same run-length-capping requirement as `hyperloglog`,
  `hyperloglogplusplus`, and `loglog`: the low `p` bits of the shifted hash
  are structural zero padding, not entropy, so an uncapped all-zero suffix
  would silently inflate a register's contribution to the arithmetic-mean
  branch well beyond what the real entropy supports. This is capped at
  `64-p` and regression-tested by `TestAdaptiveZeroItemNoCollapse`, mirroring
  the equivalent fix and test in its register-based siblings.

## Complexity

- **Time**: `New` and `Reset` are O(m). `Add` is O(1). `Estimate` is O(m): it
  scans every register once to compute both the arithmetic-mean sum and the
  empty-register count needed to pick a branch.
- **Space**: O(m), one byte per register, `m = 2^p`, `p` in `[4, 16]`.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (`p=14`; see `benchmark_report.html`): `Add` ~7.1 ns/op, `Estimate`
~24.6 µs/op, Space 16432 bytes, AAE 175, ARE ~0.0040 - identical to plain
`HyperLogLog`'s ARE at the same tier, since both sketches share the same
index/run-length hashing and both land in their respective Linear Counting
small-range branch at this cardinality, reducing to the same formula over
the same empty-register count.

## Parameters

`New(p uint8) (*Sketch, error)`

- **p** (`uint8`): The precision, controlling how many registers the sketch
  uses (`m = 2^p` registers, one byte each). Must be in `[4, 16]`. A higher
  `p` means more registers and therefore more memory, but a lower estimation
  error (both for the Linear Counting branch and the LogLog branch, since
  both average over all `m` registers); a lower `p` trades accuracy for a
  smaller footprint. `p` also directly sets the point at which the internal
  `beta/beta0` switch fires, since `beta = zeros/m` depends on `m`.

## When to Use

`AdaptiveCounting` is a strong default when a single deployed precision `p`
must serve workloads that span both small and large cardinalities, since it
automatically picks the more accurate of Linear Counting or LogLog per query
without any caller-side tuning. Prefer `HyperLogLog` or
`HyperLogLogPlusPlus` instead when cardinality is reliably large and
consistently well above the `beta0` crossover, since their harmonic-mean
estimator has lower variance than LogLog's arithmetic mean in that regime.
Prefer `AdaptiveCounting` over plain `LogLog` whenever cardinality could
plausibly be small: `LogLog` in this package has no small-range correction
at all beyond returning 0 for an empty sketch, while `AdaptiveCounting`'s
beta-ratio switch is exactly the feature that closes that gap, at identical
per-register memory cost.
