# Walkers (Walker's Alias Method)

Exact `O(1)` discrete sampling via the classic alias method: a two-column
table of per-item probability cutoffs and alias indices lets `Draw()`
resolve any item in a single random draw, one unbiased index computation,
and one fixed-point comparison - no loop, no CDF scan.

## Theoretical Foundation

- **Paper**: "On the Alias Method for Generating Random Variables from a
  Discrete Distribution" (construction-time improvement over Alastair J.
  Walker's 1974 original, "New fast method for generating discrete random
  numbers with arbitrary distributions")
- **Authors**: Richard A. Kronmal and Arthur V. Peterson, Jr.
- **Year**: 1979
- **Venue**: The American Statistician, Vol. 33, No. 4, pp. 214-218
- **Core Principle**: Scale each probability by `n` so the average is
  exactly 1. Items with scaled probability below 1 ("small") and at or
  above 1 ("large") are paired up: a small item keeps a fraction of its own
  bucket and the remainder of that bucket is filled by (aliased to) a large
  item, which has its own scaled probability reduced by the amount donated.
  Repeating this redistribution over all `n` buckets produces exactly `n`
  two-outcome buckets, each either fully one item or split between one item
  and its alias - letting `Draw()` pick a uniformly random bucket and then
  a single weighted coin flip between that bucket's item and its alias.
- **Note**: This implementation stores cutoff/alias pairs as an
  array-of-structs (`entry{Cutoff, Alias}`) so both fields for the same
  index share a cache line, and represents each cutoff as a fixed-point
  `uint64` in `[0, 2^64)` rather than a `float64`, per AGENTS.md's
  fixed-point sampling guidance. `Draw()` derives both the bucket index and
  the coin-flip value from a single `rng.Uint64()` call via `bits.Mul64`
  (Lemire's multiply-shift trick), rather than drawing two separate random
  numbers.

## Complexity

- **Time**: `New` is `O(n)` (the small/large partition-and-redistribute
  pass visits each item a constant number of times). `Draw()` is `O(1)`:
  one `rng.Uint64()`, one `bits.Mul64`, one table lookup, one comparison.
- **Space**: `2N` 64-bit words (one `entry{Cutoff, Alias}` pair per item) -
  the standard, compact alias-table footprint.

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across distributions): `Walkers.Draw()`
ran 9.28-18.67 ns/op for `N=10,000` across uniform/skewed/zipf/sparse
weights, using a constant 160,048 bytes (16 bytes/item regardless of `N` or
distribution) - essentially tied with [`vose`](../vose) (6.94-15.59 ns/op,
same table layout and footprint) since both packages share the identical
`entry`/`bits.Mul64` draw path and differ only in how the alias table is
*constructed*. Both scale the same way: at `N=1,000,000` uniform, `Walkers`
measured 49.89 ns/op at 16,000,048 bytes (still 16 bytes/item). Use
`Walkers` (or `vose`) as the default choice for exact `O(1)` sampling with
compact, predictable `2N`-word memory: both are dramatically smaller than
[`fivetable`](../fivetable) (267-360 bytes/item depending on distribution
and `N`) and avoid the per-draw linear-scan tail of
[`guidetable`](../guidetable) (12 bytes/item, but scan length varies with
weight skew) or the rejection-loop retries of
[`systematic`](../systematic) (14-16 bytes/item, 27.54-96.71 ns/op depending on
`N`). Prefer [`quantized`](../quantized) instead when the host environment
should avoid floating-point entirely even during construction, or simply
for better throughput and half the memory - `quantized` applies this same
alias construction but represents weights as fixed-point integers
throughout, including `New`, and measured faster than both `Walkers` and
`Vose` at every `N` and distribution tested here.

## Parameters

`New(weights []uint64, rng urand.Source) *Walkers`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; weights are scaled to `n` and partitioned by a high/low (`HL`) index array to build the cutoff/alias table. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the table slot and the cutoff comparison. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
