# Naive

Exact sampling from a discrete distribution via the most basic possible
technique: a linear scan of the cumulative distribution function (CDF) in
original item order, with no sorting, tree structure, or lookup table.

## Theoretical Foundation

- **Paper**: No specific paper is cited for this package — `papers/REFERENCES.md`
  has no entry for `pkg/sampling/solitaire/naive`, and the source file's
  own doc comment gives only a plain description ("simple linear scan
  sampling method"), with no citation at all.
- **Authors**: N/A
- **Year**: N/A
- **Venue**: N/A
- **Core Principle**: Build a fixed-point CDF over items in their
  original (unsorted) order — each entry `i` holds the exact fixed-point
  rescale of `cumulativeWeight[i]/sum` into `[0, 2^64)` (via `bits.Mul64`/
  `bits.Div64`, not a float64 multiply, to avoid rounding a fraction up to
  exactly `1.0` before the final index and corrupting the CDF). `Draw()`
  draws one `rng.Uint64()` and scans the CDF linearly from index 0 until
  it finds the first entry whose threshold is `>=` the draw.
- **Note**: This is the textbook baseline every other sampler in this
  package improves on in some dimension (search order, tree structure,
  alias redistribution, succinct encoding, or approximation) — it exists
  as a correctness reference and a worst-case/best-case throughput
  bookend, not because it implements a named published algorithm.

## Complexity

- **Time**: `New` is `O(n)`. `Draw` is `O(n)` worst case (and average
  case, since items are not reordered by probability) — every item before
  the selected one is visited on every call.
- **Space**: `O(n)` — one fixed-point CDF threshold (`uint64`) per item,
  no additional structure.
- **Measured**: `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
  shows `Draw`'s cost is highly sensitive to where in the *original* index
  order the heavy items happen to fall — not a deliberate ordering, just
  incidental to the input. At `N=10,000`: 9415 ns/op (uniform), 13363
  ns/op (skewed), 1886 ns/op (zipf), 12295 ns/op (sparse). At
  `N=1,000,000`: roughly 0.9-1.1 ms/op across all four distributions. The
  zipf case's unusually low cost at `N=10,000` reflects that the test
  generator happens to place the heaviest-weighted item at a low index,
  which `Naive`'s original-order scan reaches quickly — a coincidence of
  input order, not a property the algorithm guarantees (contrast with
  [`venkatraman`](../venkatraman), which achieves a similar speedup
  deliberately, via sorting, regardless of input order).

## When to Use

Use `Naive` as a correctness baseline, for very small `n`, or whenever the
weight distribution is close to uniform — the measured numbers above show
it is not just simpler than [`venkatraman`](../venkatraman) but actually
*faster* under uniform weights at scale (1,117,365 ns/op vs. 3,135,544
ns/op at `N=1,000,000`), since `Venkatraman`'s sort and extra permutation
array buy nothing when no item dominates the weight, while still costing
an extra array's worth of cache pressure per `Draw`. Prefer `Venkatraman`
instead whenever the distribution is skewed enough that sorting by
descending probability pays for itself, and [`binary`](../binary) for a
guaranteed `O(log N)` worst case regardless of distribution shape. For
near-`O(1)` exact sampling, use the alias-method family
([`walkers`](../walkers), [`vose`](../vose), [`quantized`](../quantized),
[`guidetable`](../guidetable)) or the succinct-sampling family
([`systematic`](../systematic), [`succinct`](../succinct),
[`nonsystematic`](../nonsystematic)); for approximate `O(1)` sampling with
a tunable error bound, use [`additive`](../additive).

## Parameters

`New(weights []uint64, rng urand.Source) *Naive`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from, used in the order given to build the fixed-point cumulative distribution that `Draw()` scans linearly. Item `i` is drawn with probability `weights[i] / sum(weights)`. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick a uniform point for the linear CDF scan. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
