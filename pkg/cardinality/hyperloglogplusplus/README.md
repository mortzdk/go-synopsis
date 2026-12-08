# HyperLogLogPlusPlus

The practical, production-hardened successor to plain `HyperLogLog`: the same
register-and-harmonic-mean core, plus an empirically bias-corrected estimator
and a sparse, low-memory representation for the common case where cardinality
starts (or stays) small.

## Theoretical Foundation

- **Paper**: "HyperLogLog in Practice: Algorithmic Engineering of a State of The Art Cardinality Estimation Algorithm"
- **Authors**: Stefan Heule, Marc Nunkesser, Alexander Hall
- **Year**: 2013
- **Venue**: EDBT 2013, pp. 683-692
- **Core Principle**: Two of the paper's three refinements over plain
  HyperLogLog are implemented. (1) Empirical bias correction (Section 5.2):
  rather than a single `2.5m` small-range cutoff, the raw harmonic-mean
  estimate is corrected via 6-nearest-neighbor interpolation over the paper's
  own published `(rawEstimate, bias)` data points (embedded in `biasdata.go`),
  switching to plain Linear Counting below a precision-specific empirical
  threshold - matching the paper's "HllFinal" procedure exactly. (2) Sparse
  representation (Section 5.3): below a quarter of the dense array's size,
  registers are stored as a sorted, deduplicated list of `(index, rho)`
  pairs instead of a full `m`-byte array, permanently converting to dense
  once that list grows past `m/4` entries.
- **Note**: Not implemented: the paper's higher sparse-mode precision `p'`
  with varint/difference byte encoding (Sections 5.3.1-5.3.2), which exists
  specifically to let sketches built at different precisions be merged -
  `cardinality.Estimator` has no `Merge` method, so nothing here could use
  that extra precision. The same run-length overflow hazard as plain
  `hyperloglog` applies here, but it corrupts two independent things rather
  than one: in dense mode an uncapped run of 65 overflows the harmonic sum to
  `+Inf`; in sparse mode, `rho` is packed into a fixed 6-bit field
  `(idx<<6)|rho`, and 65's 7th bit collides with `idx`'s own low bit,
  silently corrupting the stored index too (`TestHyperLogLogPlusPlusZeroItemSparsePackingNotCorrupted`
  checks this specifically, since the later `&0x3f` mask erases the overflow
  evidence from a naive read-back). A head-to-head empirical comparison
  against plain `HyperLogLog` at `p=11` (both hashing to 64 bits) showed
  comparable bias at every tested cardinality, including near the switchover
  threshold where the paper's own 32-bit-hash showcase shows the largest
  gap - the sparse representation's memory reduction at low cardinality
  remains the clearest independently-verified benefit of this package over
  plain `HyperLogLog`. **Known limitation**: `Estimate` mutates internal
  sparse state (it calls `flushSparse`, which merges and sorts the pending
  buffer) while in sparse mode, so concurrent calls to `Estimate` - even
  without a concurrent `Add` - are unsafe; this is documented but not fixed.

## Complexity

- **Time**: `New` is O(1) (starts sparse, no allocation). `Add` is amortized
  O(1) while sparse (append to an unsorted staging buffer, with a periodic
  O(k log k) sort-and-merge every 128 inserts) and O(1) once converted to
  dense. `Estimate` triggers a flush as a side effect while sparse (so its
  cost depends on how much is pending); once dense it is O(m), the same
  full-register scan as plain `HyperLogLog`.
- **Space**: O(min(distinct items, m/4)) while sparse, at 4 bytes per packed
  entry; O(m) once dense, one byte per register. `m = 2^p`, `p` in `[4, 16]`.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (`p=14`; see `benchmark_report.html`): `Add` ~21.6 ns/op, `Estimate`
~47.5 µs/op, Space 16480 bytes, AAE 175, ARE ~0.0040.

## Parameters

`New(p uint8) (*Sketch, error)`

- **p** (`uint8`): The precision, controlling the eventual dense register
  count (`m = 2^p` registers, one byte each) and the point at which the
  sparse-to-dense conversion happens (once the sparse list exceeds `m/4`
  entries). Must be in `[4, 16]`. Higher `p` reduces relative error (more
  registers to average over) at the cost of more memory once the sketch is
  dense, and also selects which of the paper's precomputed bias-correction
  and small-range threshold tables (`biasdata.go`) `Estimate` interpolates
  against; lower `p` keeps memory small but widens the error bound.

## When to Use

`HyperLogLogPlusPlus` should be the default choice among this package's
register-based estimators for most production workloads: it strictly adds a
lower-memory sparse mode and tighter bias correction on top of plain
`HyperLogLog` at the same `p`, with no accuracy regression observed in
testing. Prefer plain `HyperLogLog` instead only when you want to avoid this
package's one documented caveat (the non-thread-safe, state-mutating
`Estimate` while sparse) or its embedded bias-correction tables, and are
willing to trade that for plain HyperLogLog's simpler, always-dense
implementation. Prefer `LinearCounting` when the maximum cardinality is small
and known in advance and a simple, flat bitmap is preferable to sparse/dense
register-list bookkeeping. Prefer `AdaptiveCounting` or `LogLog` only if you
specifically need their particular estimator formulas (arithmetic mean, or an
explicit beta-ratio switch) rather than this package's empirically-tuned bias
correction.
