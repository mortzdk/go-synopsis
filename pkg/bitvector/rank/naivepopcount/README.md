# Naive Popcount

The baseline against which every other structure in this package is
measured: no precomputed directory at all, just a single
`Bitvector.OnesInRange(0, i)` scan from the start of the bitvector on every
`Rank` call. Zero extra space, linear time per query.

Like every `Rank` implementation in this package, NaivePopcount's `New()`
only wraps the backing `bitvector.Bitvector` - it has no directory to
build, so there is no stale-directory hazard from a later mutation the way
there is for the indexed implementations. See the [parent
README](../README.md) for the full hazard note that applies to the other,
indexed structures in this family.

## Theoretical Foundation

- **Paper**: None. This is the straightforward, textbook approach to rank
  - a direct sequential popcount scan - rather than a technique from a
  specific publication, and is not attributed to any paper in
  `papers/REFERENCES.md`.
- **Core Principle**: Answer `Rank(i)` by counting the set bits in `[0,
  i)` directly, delegating to the backing `Bitvector`'s own
  `OnesInRange`, which itself uses hardware popcount word-by-word. No
  auxiliary directory is built or consulted.
- **Note**: This implementation exists primarily as a correctness oracle
  and a performance floor - every other structure in this package is a
  refinement that trades some construction-time work and extra space for
  a `Rank` call that no longer has to touch every preceding bit.

## Complexity

- **Time**: $O(N)$ per query - every call rescans from the start of the
  bitvector up to index `i`, with no precomputed state to skip ahead.
- **Space**: `0` - `Space()` reports only the size of the wrapper struct
  itself; no directory is allocated.

## When to Use

Use NaivePopcount only as a correctness reference or a performance
baseline, never on a hot path: it is, measured, roughly two orders of
magnitude slower than every indexed structure in this package (see the
[parent README's benchmark table](../README.md#benchmarks-1m-bits)), since
it has no precomputed directory to amortize construction cost against
repeated queries. Any workload issuing more than a handful of `Rank` calls
against the same bitvector should use one of the indexed implementations
instead - [`popcount`](../popcount) or [`rank9`](../rank9) for a
general-purpose default, or [`poppy`](../poppy)/[`rrr`](../rrr)/[`ef`](../ef)
when space is the binding constraint.
