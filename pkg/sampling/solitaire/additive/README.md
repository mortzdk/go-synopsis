# Additive

Approximate sampling from a discrete distribution via a single flat
condensed lookup table of size `ceil(1/epsilon)`, trading a small,
tunable approximation error for the fastest possible `Draw()` — one table
index, no search and no rejection loop.

## Theoretical Foundation

- **Paper**: "Generating Discrete Random Variables in a Computer"
- **Authors**: George Marsaglia
- **Year**: 1963
- **Venue**: Communications of the ACM, Vol. 6, No. 1, pp. 37-38
- **Core Principle**: Build a flat table of `ceil(1/epsilon)` entries,
  assigning each item a contiguous run of entries proportional to its
  share of total weight (`weights[i]/sum * tableSize`, rounded to whole
  table slots). `Draw()` is then a single uniform index into that table —
  no CDF search, no construction-time sort, no per-call rejection test.
  The approximation error per item is bounded by how finely the table
  quantizes its true probability (at most roughly `1/tableSize = epsilon`
  absolute error from the rounding step), which is the price paid for
  `O(1)`-table-lookup `Draw` with no per-call branching at all.
- **Note**: `papers/REFERENCES.md` records "no freely-accessible copy
  found (no local PDF)" for this 1963 paper — it is cited here on the
  strength of a secondary source, Marsaglia, Tsang & Wang (2004)
  ("Fast Generation of Discrete Random Variables," the same paper behind
  [`fivetable`](../fivetable)), whose "Method I" section explicitly
  attributes this condensed table-lookup baseline technique to Marsaglia
  (1963). Unlike every other sampler in this package, `additive.New` takes
  an explicit `epsilon` parameter (`New(weights, epsilon, rng)`, not just
  `New(weights, rng)`) — it is the only sampler here whose accuracy is a
  caller-tunable construction-time knob rather than a fixed property of
  the algorithm.

## Complexity

- **Time**: `New` is `O(n + 1/epsilon)` (one pass to sum weights, one pass
  to fill the table). `Draw` is `O(1)` — a single `bits.Mul64` split of one
  `rng.Uint64()` draw directly indexes the table, no loop or search at all.
- **Space**: `O(1/epsilon)` `uint64` words for the table — independent of
  `n` once the table is built, though the table itself must have at least
  `n` entries to represent every item, so effective space is
  `O(max(n, 1/epsilon))`.
- **Measured**: `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
  (table size fixed via `epsilon=0.0001`) confirms `Draw`'s cost is
  independent of both `N` and distribution shape, as the single-table-lookup
  design predicts: 14.05-14.70 ns/op at `N=10,000` and 17.78-18.11 ns/op
  at `N=1,000,000`, across every tested distribution (uniform, skewed,
  zipf, sparse) — the only sampler in this package whose `Draw` time does
  not grow with `N` at all, not even sub-linearly.

## When to Use

Use `Additive` when `Draw` throughput matters more than exactness and a
bounded, caller-chosen approximation error (`epsilon`) is acceptable — it
is the simplest and among the fastest samplers in this package precisely
because it does no per-call search, comparison, or rejection test at all,
unlike every *exact* sampler here ([`naive`](../naive),
[`venkatraman`](../venkatraman), [`binary`](../binary),
[`succinct`](../succinct), [`nonsystematic`](../nonsystematic), or the
alias-method family). The tradeoff is memory and precision: a very small
`epsilon` drives the table size up toward (or past) what an exact alias
method ([`walkers`](../walkers), [`vose`](../vose)) would use for the same
`n`, at which point an exact `O(1)` method is strictly better on both
space and accuracy. Choose `Additive` specifically when a loose error
tolerance lets you keep the table small relative to `n`.

## Parameters

`New(weights []uint64, epsilon float64, rng urand.Source) *Additive`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`. The slice must be non-empty and the weights must sum to a non-zero value, or `New` returns `nil`.
- **epsilon** (`float64`): the maximum acceptable absolute approximation error, which directly sets the lookup table size to `ceil(1/epsilon)`. A smaller `epsilon` produces a finer-grained table that tracks the true weights more closely, at the cost of more memory and slower `New`; a larger `epsilon` keeps the table (and construction time) small but quantizes each item's probability more coarsely.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()`. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
