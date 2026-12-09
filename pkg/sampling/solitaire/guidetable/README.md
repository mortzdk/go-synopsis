# GuideTable (Chen & Asau's Guide Table Method)

Exact discrete sampling via an indexed CDF scan: a small "guide" table maps
a bucketed random value directly to a nearby starting position in the
cumulative distribution, so `Draw()`'s subsequent linear scan only needs to
cover the handful of items near that starting point rather than the whole
CDF.

## Theoretical Foundation

- **Paper**: "On Generating Random Variates from an Empirical Distribution"
- **Authors**: H. C. Chen and Y. Asau
- **Year**: 1974
- **Venue**: AIIE Transactions, Vol. 6, No. 2, pp. 163-166
- **Core Principle**: Build the cumulative distribution function (CDF) over
  the `n` weights, same as a naive linear-scan sampler would. Additionally
  build an `m`-entry guide table where entry `j` stores the smallest CDF
  index whose cumulative probability is at least `j/m`; drawing a uniform
  value `U` then starts the linear CDF scan at `guide[floor(U*m)]` instead
  of at index 0, skipping directly past all the probability mass below that
  bucket. With `m = n`, the expected number of scan steps from the guide
  table's starting point is `O(1)` on average (though not worst-case
  bounded, unlike the alias method).
- **Note**: No freely-accessible copy of this Taylor & Francis-paywalled
  paper was found; the core index/guide-table idea matches this package's
  construction exactly (see `papers/REFERENCES.md`). The implementation
  builds two parallel CDFs: an approximate `float64` one used only to seed
  the guide table's starting indices (rounding error there just shifts
  where the linear scan starts by a step or two, which self-corrects), and
  an exact fixed-point `uint64` CDF (via `bits.Mul64`/`bits.Div64`) used for
  the actual draw-time comparison. `TestGuideTable_CDFPrecision` is a
  regression test for a real bug class this split guards against: a
  `float64`-only rescale of `currentSum/sum` to a `uint64` cutoff can round
  to exactly `1.0` before the final index is reached, silently truncating
  an out-of-range conversion to roughly 50% instead of the correct
  near-100% cutoff - the fixed-point path does not exhibit this.

## Complexity

- **Time**: `New` is `O(n)` to build both the CDF and the guide table.
  `Draw()` is `O(1)` *on average* (one `rng.Uint64()`, one `bits.Mul64` to
  pick the guide bucket, then a short linear scan whose expected length is
  `O(1)` but not worst-case-bounded for pathological weight distributions).
- **Space**: `O(n)` - an `n`-entry `uint64` CDF plus an `m = n`-entry
  `uint32` guide table (roughly 12 bytes/item).

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across distributions): `GuideTable.Draw()`
ran 14.13-28.11 ns/op for `N=10,000` across uniform/skewed/zipf/sparse
weights (120,080 bytes, 12 bytes/item - a constant footprint at every `N`
and distribution tested), generally slower than the alias-method packages
at the same `N` - [`walkers`](../walkers) 9.28-18.67 ns/op,
[`vose`](../vose) 6.94-15.59 ns/op, [`quantized`](../quantized) 7.41-15.56
ns/op - but consistently faster than [`systematic`](../systematic)
(27.54-42.67 ns/op) and competitive with [`fivetable`](../fivetable)
(10.17-26.60 ns/op, but at 267-354 bytes/item vs. `GuideTable`'s constant
12). At `N=100,000`, `GuideTable` measured 21.54-37.02 ns/op across
distributions (1,200,080 bytes, still 12 bytes/item), and at
`N=1,000,000` uniform it measured 69.52 ns/op (12,000,080 bytes) - its
scan length, unlike the alias method's strict `O(1)` worst case, grows
somewhat with weight skew and `N`, visible in the widening gap to
`quantized` at larger sizes.

Prefer `GuideTable` when a true `O(1)`-worst-case alias table's `2N`-word
footprint is unacceptable but `fivetable`'s much larger, distribution-
dependent table is unacceptable too, and average-case (not worst-case)
timing is good enough: its `O(n)` space is predictable and its per-item
cost (12 bytes) sits between the alias methods' 8-16 bytes/item and
`fivetable`'s 132-360 bytes/item. For strict worst-case `O(1)` draws with
comparable or smaller memory, prefer [`walkers`](../walkers),
[`vose`](../vose), or [`quantized`](../quantized) instead.

## Parameters

`New(weights []uint64, rng urand.Source) *GuideTable`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; `n = len(weights)` also fixes the size of the guide table (`m = n`) used to seed each `Draw()`'s linear scan. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the guide-table bucket and fractional offset. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
