# Systematic (Systematic Sampling)

Exact discrete sampling via systematic rounding plus rejection: weights are
rounded into a flat array sized close to `n` (not `2N`), and `Draw()` picks
a uniformly random array slot, accepting immediately except on an item's
first occurrence in the array, where a precomputed fixed-point cutoff
decides whether to accept or redraw.

## Theoretical Foundation

- **Paper**: "Succinct Sampling from Discrete Distributions"
- **Authors**: Karl Bringmann and Kasper Green Larsen
- **Year**: 2013
- **Venue**: ACM STOC 2013
- **Core Principle**: For each item `i`, round its scaled weight
  `w_i * n / sum(w)` to `floor(...) + 1` copies in a flat array `A`
  (systematic rounding, so every item gets at least one slot and the array
  length stays close to `n` rather than growing with weight skew). Because
  this rounds every weight *up*, naively returning `A[random index]` would
  over-represent items whose true weight was not already an exact multiple
  of the rounding unit. `Draw()` corrects this: only the *first* occurrence
  of an item's value within `A` is subject to an accept/reject test (using
  that item's fractional rounding remainder as the acceptance
  probability); every other occurrence is accepted unconditionally. This
  reduces the alias method's storage redundancy down toward the paper's
  "as little as a single redundant bit" bound, while keeping array-index
  draws dominant over rejections.
- **Note**: This package shares its citation with [`succinct`](../succinct)
  and [`nonsystematic`](../nonsystematic), which implement the paper's
  more space-aggressive read-only "systematic" and "non-systematic"
  settings respectively; `systematic.go` here is the simpler, mutable,
  array-based construction the paper's systematic-sampling section
  describes, not those packages' succinct bit-level encodings. `Draw()`
  derives both the array index and the fixed-point accept/reject draw from
  a single `rng.Uint64()` via `bits.Mul64`, matching the same pattern
  `vose`/`walkers` use for their alias-table lookups, and
  `TestSystematicInclusionProbability` directly verifies the fixed-point
  rewrite reproduces each item's target `weights[i]/sum(weights)`
  probability to within a tolerance calibrated against the algorithm's
  own binomial sampling noise floor.

## Complexity

- **Time**: `New` is `O(n)` to size and fill array `A` and precompute each
  item's `acceptCutoff`. `Draw()` is `O(1)` *expected*: most draws land on
  a non-first occurrence and accept immediately; a first-occurrence draw
  rejects with probability `1 - frac`, so the expected number of
  `rng.Uint64()` calls per successful draw is bounded but not fixed, unlike
  a true worst-case-`O(1)` alias table.
- **Space**: `O(n)` - the array `A` has length between `n` and roughly
  `2n` (each item contributes `floor(w_i*n/sum)+1` slots), plus one
  `uint64` `acceptCutoff` per item. (An earlier version of this file also
  retained the caller's `weights` slice as a field, but never read it after
  construction - `Draw` only ever needs `A`/`acceptCutoff` - so it was
  dropped as pure dead weight, not a space/speed tradeoff.) Measured at
  14-16 bytes/item across all tested `N` and distributions (uniform,
  skewed, zipf, sparse) - notably stable compared to
  [`fivetable`](../fivetable)'s highly distribution-dependent footprint.

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across distributions):
`Systematic.Draw()` ran 27.54-42.67 ns/op for `N=10,000` across
uniform/skewed/zipf/sparse weights (140,064-160,064 bytes, 14-16
bytes/item), and 34.10-53.87 ns/op at `N=100,000` (1,385,664-1,600,064
bytes, still 14-16 bytes/item) - slower than the alias-method packages at
comparable sizes ([`walkers`](../walkers) 8.66-29.24 ns/op,
[`vose`](../vose) 6.94-43.86 ns/op, [`quantized`](../quantized) 7.41-36.36
ns/op across `N=10,000` to `N=100,000`) due to the occasional
rejection-loop retry on first-occurrence array slots. At `N=1,000,000`
uniform, `Systematic` measured 96.71 ns/op (16,000,064 bytes). Its
measured per-item space (14-16 bytes) sits between the alias methods'
8-16 bytes/item and [`guidetable`](../guidetable)'s constant 12
bytes/item, and far below [`fivetable`](../fivetable)'s 132-360
bytes/item at the same sizes.

Prefer `Systematic` when the application already needs this package's
specific array-based representation (e.g. as a stepping stone toward
[`succinct`](../succinct) or [`nonsystematic`](../nonsystematic)'s more
memory-aggressive encodings of the same rounding scheme) or when its
`O(n)`-to-`O(2n)` space bound and expected-`O(1)` draw cost are an
acceptable trade for not needing an explicit alias table. For strict
worst-case `O(1)` draws with no rejection loop and comparable or smaller
memory, prefer [`walkers`](../walkers), [`vose`](../vose), or
[`quantized`](../quantized) instead.

## Parameters

`New(weights []uint64, rng urand.Source) *Systematic`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; each weight controls how many slots that item claims in the internal rounded-count array and the fixed-point accept cutoff used on its first occurrence. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the array slot and resolve the occasional rejection-loop retry. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
