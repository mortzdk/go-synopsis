# MinCount (k-Minimum Values)

An intuitive order-statistic cardinality estimator: track the `k` smallest
values a hash function produces over the stream in a bounded max-heap, and
derive the distinct count from how small the `k`-th smallest value actually
is - the more distinct items seen, the smaller that value tends to be.

## Theoretical Foundation

- **Paper**: "Order statistics and estimating cardinalities of massive data sets"
- **Author**: Frédéric Giroire
- **Year**: 2005
- **Venue**: 2005 International Conference on Analysis of Algorithms, DMTCS proc. AD, pp. 157-166
- **Core Principle**: Normalize each item's hash into `(0, 1]` and maintain a
  bounded max-heap of the `k` smallest values seen. The "inverse family"
  estimator is `n_hat = (k-1) / U_(k)`, where `U_(k)` is the `k`-th smallest
  normalized value (i.e. the current heap maximum, `heap[0]`) - this matches
  the paper's estimator exactly, with a standard error around `1/sqrt(k)`.
  Before the heap fills (fewer than `k` distinct items seen), the count is
  exact: it is just the number of items in the heap.
- **Note**: The source file's previous "Grounded in" comment said
  "multisets" where the paper's real title says "massive data sets";
  corrected. **Found and fixed a real performance issue, not an accuracy
  one**: `Add`'s duplicate-item check (needed because, unlike register-based
  estimators where re-adding an item is naturally idempotent, an explicit
  top-`k` list is not) used to be an O(k) linear scan over the entire heap
  on *every* call, not just true duplicates. It is now a `map[uint64]struct{}`
  mirroring exactly the raw hashes currently held in the heap (bounded at `k`
  entries, so no space-complexity change), giving O(1) average duplicate
  detection - confirmed by a dedicated benchmark (`BenchmarkDuplicateAdd`)
  showing the old code scaling linearly with `k` (k=64: ~110 ns, k=1000:
  ~780 ns, k=10000: ~12,500 ns) against the new code's flat ~30-38 ns
  regardless of `k`. `TestMinCountDuplicateAddIdempotent` verifies re-adding
  an already-tracked (or already-evicted) item never changes the estimate.

## Complexity

- **Time**: `New` is O(k). `Add` is O(1) average in the common case (an
  incoming hash that cannot beat the current heap maximum is rejected
  immediately), and O(log k) worst case when it does beat the maximum and
  must be inserted or must replace the evicted maximum via a heap
  sift. `Estimate` is O(1): it reads the heap root directly - no sort or
  rescan is needed, since the max-heap invariant already keeps `U_(k)` at
  `heap[0]`.
- **Space**: O(k): a value heap, a parallel raw-hash array kept in lockstep
  for eviction bookkeeping, and the `seen` duplicate-detection set, each
  bounded at `k` entries.

Measured in this repo's `BenchmarkCardinalityEstimation` suite, high-precision
tier (see `benchmark_report.html`): `Add` ~26.8 ns/op, `Estimate` ~6.1 ns/op
(the fastest `Estimate` of any sibling in this package, since it is a single
field read rather than a register scan), Space 8040 bytes, AAE 2036, ARE
~0.047, consistent with the `1/sqrt(k)` standard-error expectation for this
tier's configured `k`.

## Parameters

`New(k int) (*Sketch, error)`

- **k** (`int`): How many of the smallest normalized hash values to retain in
  the bounded max-heap (the order statistic the estimate is derived from).
  Must be `>= 2`. A larger `k` lowers the estimator's standard error
  (roughly `1/sqrt(k)`), since the estimate is averaged over more order
  statistics, but costs more memory (a heap slot, a raw hash, and a
  duplicate-detection set entry per tracked value, around 24 bytes each) and
  a slightly higher worst-case `Add` cost (`O(log k)` heap sift on
  insertion/eviction); a smaller `k` is cheaper but noisier.

## When to Use

Choose `MinCount` when an explicit, inspectable top-`k` set of smallest
hashes is useful beyond just the cardinality estimate itself (e.g. as a
sample of the key space), or when a simple, easy-to-reason-about
order-statistic estimator is preferred over a register array. Its `Estimate`
is the cheapest in this package per call, but at comparable error it needs
roughly `k` times more memory per tracked item (a heap slot, a raw hash, and
a dedup-set entry, around 24 bytes total) than the one-byte-per-register cost
of `HyperLogLog`, `HyperLogLogPlusPlus`, `AdaptiveCounting`, or `LogLog` for
a similar error budget - prefer those instead when memory is tight. Prefer
`HyperBitBit` instead of `MinCount` if a fixed, non-tunable constant-size
footprint is the actual requirement rather than a `k`-parameterized one.
