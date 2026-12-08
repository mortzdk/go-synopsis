# LinearCounting

A fast, bitset-backed cardinality estimator: each item hashes to one bit of a
fixed-size bitmap, and the estimated distinct count is derived from the
fraction of bits still unset. Simple, accurate at small-to-moderate scale, but
its memory must be pre-sized for the expected maximum cardinality.

## Theoretical Foundation

- **Paper**: "A Linear-Time Probabilistic Counting Algorithm for Database Applications"
- **Authors**: Kyu-Young Whang, Brad T. Vander-Zanden, and Howard M. Taylor
- **Year**: 1990
- **Venue**: ACM Transactions on Database Systems, Vol. 15, No. 2, pp. 208-229
- **Core Principle**: Maintain an `m`-bit bitmap. Each item hashes to one bit
  position (`h mod m`) and sets it. The maximum-likelihood estimator is
  `n_hat = -m * ln(V/m)`, where `V` is the number of bits still zero - this
  implementation tracks the set-bit count incrementally on every `Add`, so
  `Estimate` only has to read that counter rather than rescan the bitmap.
- **Note**: Memory scales linearly with the caller-chosen bitmap size `m`
  (bits), not with `log log N` the way the register-based estimators in this
  package do - `m` must be picked up front for the expected maximum
  cardinality (the package's own doc comment suggests `m = 65536` bits, i.e.
  8 KB, for cardinalities up to roughly `10^5`). Once the bitmap is fully
  saturated (`zeros == 0`), `Estimate` falls back to returning `m` itself
  rather than diverging the logarithm. Unlike every register-run estimator
  in this package (`hyperloglog`, `hyperloglogplusplus`, `adaptive`,
  `loglog`), `Add` never computes a leading/trailing run length - it is a
  single modulo and bit test/set - so it is structurally immune to the
  run-length-overflow bug class those packages had to cap and regression-test
  for an all-zero hash suffix; there is no equivalent failure mode here to
  regress.

## Complexity

- **Time**: `New` is O(m) (allocates the backing bitvector). `Add` is O(1): one
  hash, one modulo, one bit test-and-set. `Estimate` is O(1): the set-bit
  count is maintained incrementally on `Add`, so `Estimate` only computes
  `-m * ln(zeros/m)` from that running counter, with no full-bitmap scan.
- **Space**: O(m) bits (`m/8` bytes), where `m` is the caller-supplied bitmap
  size, independent of any precision parameter used elsewhere in this
  package.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (see `benchmark_report.html`): `Add` ~43.2 ns/op, `Estimate` ~45.0 ns/op
(both cheap and of comparable cost, since neither scans the bitmap), Space
32824 bytes, AAE 61, ARE ~0.0014 - the lowest observed error among this
package's siblings at that tier, reflecting its generously-sized bitmap
relative to the tested cardinality.

## Parameters

`New(m uint64) *Sketch`

- **m** (`uint64`): The number of bits in the backing bitmap. This must be
  pre-sized for the expected maximum cardinality: each item sets one bit
  (`hash mod m`), and once too many bits are set the logarithmic estimator
  loses accuracy (and saturates entirely if every bit is set). A larger `m`
  supports a larger maximum distinct count and gives lower error at a given
  cardinality, at the direct cost of `m/8` bytes of memory; a smaller `m`
  saves memory but saturates (and loses accuracy) sooner. Passing `0` uses a
  default of `65536` bits (8 KB), suitable for cardinalities up to roughly
  `10^5`. Unlike the register-based estimators in this package, memory here
  does not depend on a precision parameter - it scales linearly with this
  caller-chosen bitmap size, not with `log log N`.

## When to Use

Use `LinearCounting` when the maximum cardinality is small and reasonably
well known in advance, and an `O(1)` `Estimate` (a running counter read,
cheaper even than `HyperLogLog`'s harmonic-mean register scan) is valuable.
Its weakness is that memory does not scale down gracefully: a
`HyperLogLog`/`HyperLogLogPlusPlus`/`AdaptiveCounting`/`LogLog` sketch sized
for the same maximum cardinality uses far less memory once that cardinality
is large, since their register arrays scale with `log log N` for a given
error budget rather than linearly with the maximum `N`. Prefer
`AdaptiveCounting` instead if the cardinality might span both small and large
scales and you want the same automatic switch to a LogLog-style estimator at
scale without resizing anything. Prefer `MinCount` or `HyperBitBit` only if
their respective accuracy/size knobs (an explicit top-`k` set, or a fixed
~24-byte footprint) fit your constraints better than a pre-sized bitmap.
