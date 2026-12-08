# FM Sketch (Flajolet-Martin, PCSA)

The classic probabilistic counting algorithm this entire package's register-
based family descends from: each of `m` buckets holds a full 64-bit trailing-
run bitmap rather than a single byte register, and the estimate is derived
from the average position of each bucket's first unset bit.

## Theoretical Foundation

- **Paper**: "Probabilistic Counting Algorithms for Data Base Applications"
- **Authors**: Philippe Flajolet and G. Nigel Martin
- **Year**: 1985
- **Venue**: Journal of Computer and System Sciences, Vol. 31, pp. 182-209
- **Core Principle**: PCSA (Probabilistic Counting with Stochastic
  Averaging): part of each item's hash selects one of `m = 2^p` buckets; the
  position of the first 1-bit in the remaining bits (a geometrically
  distributed run length) sets that bit within the bucket's own 64-bit
  bitmap. `Estimate` reads, per bucket, `R` = the position of the first
  0-bit (the length of the run of set bits from position 0), averages `R`
  across all `m` buckets, and computes `E = trunc(m/phi * 2^(avgR))`, using
  the paper's own magic constant `phi = 0.77351`.
- **Note**: This citation was already essentially correct in the codebase.
  Structurally, this is the most memory-hungry sibling in the package: each
  bucket is a full 64-bit bitmap (8 bytes) rather than the single
  leading-zero-run byte `hyperloglog`/`hyperloglogplusplus`/
  `adaptive`/`loglog` store per bucket - 8x the per-bucket cost for the same
  `m`. It is also the only sibling structurally immune to the run-length-
  overflow bug class the others needed a cap and a regression test for:
  `Add` forces a sentinel 1-bit into the hash before counting trailing
  zeros (`rest := h | (1 << (64-p))`), so the search is always guaranteed to
  terminate within the real-entropy bits - there is no "all-real-entropy-
  bits-are-zero" overflow case to cap, and consequently no dedicated
  zero-item regression test exists here, since there is nothing to regress.

## Complexity

- **Time**: `New` is O(m) (allocates an `m * 64`-bit bitvector). `Add` is
  O(1): one hash, one bit set. `Estimate` is O(m): it must read all `m`
  64-bit bitmap words to compute `R` per bucket and average them.
- **Space**: O(m), 64 bits (8 bytes) per bucket, `m = 2^p`, `p` in `[4, 16]` -
  8x the per-bucket memory of the byte-register siblings.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (`p=14`; see `benchmark_report.html`): `Add` ~33.6 ns/op (the slowest
`Add` among the siblings, consistent with a bitvector word write versus a
plain byte-register compare-and-store), `Estimate` ~246 µs/op (by far the
slowest `Estimate`, since every bucket's full 64-bit word must be inspected
rather than a single byte read), Space 131120 bytes (roughly 8x
`HyperLogLog`'s 16424 bytes at the same `p`), AAE 5451, ARE ~0.126 - the
worst accuracy of any sibling at this configuration.

## Parameters

`New(p uint8) (*Sketch, error)`

- **p** (`uint8`): The precision, controlling how many buckets the sketch
  uses (`m = 2^p` buckets, each a full 64-bit trailing-run bitmap). Must be
  in `[4, 16]`. A higher `p` gives more buckets to average over, which
  lowers estimation error, at the cost of 8 bytes of memory per bucket (the
  heaviest per-bucket cost in this package); a lower `p` saves memory at the
  cost of accuracy.

## When to Use

Keep `FM_Sketch` around mainly for its historical role as the direct
ancestor of `LogLog` and `HyperLogLog`, or for the specific case where a
full per-bucket bitmap of the run-length distribution (not just its
maximum) is genuinely needed for some downstream analysis. For ordinary
cardinality estimation at the same precision `p`, prefer `HyperLogLog`,
`HyperLogLogPlusPlus`, `AdaptiveCounting`, or `LogLog` instead - all four use
an eighth of this package's per-bucket memory and were observed to be
meaningfully more accurate and faster to query at the same `p` in this
repo's own benchmarks.
