# Binary

Exact sampling from a discrete distribution via a balanced binary tree of
weight sums, descending from the root to a leaf using a branchless
comparison at every level to avoid the `O(n)` worst case of a linear CDF
scan.

## Theoretical Foundation

- **Paper**: No specific paper is cited for this package — `papers/REFERENCES.md`
  has no entry for `pkg/sampling/solitaire/binary`, and the source file's
  own doc comment gives only a plain description ("balanced binary tree
  search method for sampling"), with no citation at all.
- **Authors**: N/A
- **Year**: N/A
- **Venue**: N/A
- **Core Principle**: Build a complete binary tree over a power-of-two
  number of leaves (`size`, the smallest power of two `>= n`), storing each
  item's weight at its leaf and each internal node's value as the sum of
  its two children — a standard segment-tree-style weight-sum tree.
  `Draw()` draws one uniform value in `[0, total)` (via `bits.Mul64` on a
  single `rng.Uint64()`) and descends from the root: at each node, compare
  the draw against the left child's weight sum, subtract and go right if
  the draw is `>=` that sum, otherwise go left, until reaching a leaf. The
  implementation performs this comparison branchlessly, using
  `bits.Sub64`'s borrow flag turned into an all-ones/all-zeros mask instead
  of a data-dependent `if`, to avoid the roughly 50% branch misprediction
  rate a naive per-level `if` would incur.
- **Note**: Balanced binary tree search for weighted sampling is a
  standard, widely-taught technique (closely related to a Fenwick/segment
  tree used for prefix sums) with no single canonical source — this
  package's lack of a citation is an honest reflection of that, not an
  oversight specific to this package; contrast with
  [`venkatraman`](../venkatraman), which at least documents its lack of a
  canonical source explicitly as an "unverified attribution," and with
  [`naive`](../naive), which likewise has no citation at all.

## Complexity

- **Time**: `New` is `O(n)` (leaves filled in one pass, internal sums
  computed bottom-up in one more). `Draw` is `O(log N)`, where `N` is the
  next power of two `>= n` — a fixed tree-depth number of branchless
  comparisons per call, regardless of weight skew.
- **Space**: `2N` `uint64` words (`N` the next power of two `>= n`) for the
  full tree array, following the standard "indices `1..2N-1`" binary-heap
  layout.
- **Measured**: `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
  shows `Draw` staying close to flat across all four weight-distribution
  shapes at a given `N`, as expected for an `O(log N)` method insensitive
  to skew: at `N=10,000`, 127.7 ns/op (uniform), 117.3 ns/op (skewed),
  120.3 ns/op (zipf), 122.0 ns/op (sparse); at `N=1,000,000`, 857.5 ns/op
  (uniform), 756.9 ns/op (skewed), 779.7 ns/op (zipf), 774.0 ns/op
  (sparse). The roughly 6-7x slowdown from `N=10,000` to `N=1,000,000` is
  larger than `log2 N` growth alone would predict (`13.3` to `19.9`
  levels, under 1.5x) — the benchmark's own `cache-misses/op` metric
  (rising from ~0.06 to ~15.7 over the same range) points to the `2N`-word
  tree (16MB+ at `N=1,000,000`) outgrowing cache as the dominant cost, not
  the comparison count itself.

## When to Use

Use `Binary` when you need an exact sampler with a guaranteed `O(log N)`
worst-case `Draw` time regardless of weight skew — unlike
[`naive`](../naive) or [`venkatraman`](../venkatraman), whose `O(N)` worst
case can matter for very large or adversarially-shaped distributions,
`Binary`'s cost is flat and predictable. It costs more per `Draw` than any
`O(1)` method ([`walkers`](../walkers), [`vose`](../vose),
[`quantized`](../quantized), [`guidetable`](../guidetable),
[`systematic`](../systematic), [`succinct`](../succinct),
[`nonsystematic`](../nonsystematic)), so prefer those when construction
cost or extra space for alias/succinct structures is acceptable and raw
`Draw` throughput matters more than simplicity. `Binary`'s appeal is its
conceptual simplicity (a plain weight-sum tree, no alias redistribution or
rank-index machinery) combined with asymptotic guarantees neither
`naive`/`venkatraman` (linear worst case) nor `additive` (approximate, not
exact) can offer.

## Parameters

`New(weights []uint64, rng urand.Source) *Binary`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; weights are stored as leaves of a balanced binary sum-tree sized to the next power of two above `n`. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick a uniform point in `[0, sum)` for the tree walk. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
