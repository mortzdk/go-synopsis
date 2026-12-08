# Succinct (Bringmann & Larsen Succinct Systematic Sampling)

Exact sampling from a discrete distribution using a bitvector-plus-rank-index
encoding of the alias structure instead of per-item alias tables, reducing
the redundancy of Walker's alias method down to effectively a single bit per
item while still answering `Draw()` in expected `O(1)` time.

## Theoretical Foundation

- **Paper**: "Succinct Sampling from Discrete Distributions"
- **Authors**: Karl Bringmann and Kasper Green Larsen
- **Year**: 2013
- **Venue**: ACM STOC 2013
- **Core Principle**: Build a conceptual array of `totalB` slots where item
  `i` occupies roughly `weights[i]*n/sum` slots (the systematic-sampling
  idea shared with [`systematic`](../systematic)); instead of storing that
  array explicitly, mark only each item's first slot in a compact bitvector
  and recover "which item does slot `k` belong to" via a rank query (`rank9`
  here) rather than an array lookup. `Draw()` draws a uniform slot index
  `k` in `[0, totalB)` via a single fixed-point `rng.Uint64()` split (the
  high bits select `k`, the low 64 bits of precision drive a rejection
  test), ranks `k` to the owning item, and retries only on the one
  designated boundary slot per item whose acceptance fraction is fractional.
  This collapses the alias method's `O(n log n)`-bit redundancy to as little
  as a single redundant bit.
- **Note**: This package has a real, fixed correctness history worth
  knowing about. During an earlier float64-to-fixed-point arithmetic
  conversion, `Draw()`'s "is this slot an item's first occurrence" check
  used `bv.Uint8(k+1, 1)` (the *following* slot) instead of `bv.Uint8(k, 1)`
  (the slot itself) — the conversion task's scope was "preserve existing
  semantics exactly," so the bug (already present beforehand) was
  deliberately carried forward and flagged rather than silently fixed (see
  `tasks/lessons.md` #76). It was confirmed to starve item 0 to *exactly*
  zero selection probability whenever every item's acceptance fraction
  lands on 0 (a common case, e.g. uniform weights) — items 1..n-1 were each
  tested once at the wrong (last, not first) slot, while item 0 was tested
  twice (once via a forced `k == 0` branch, once at its own, now
  misidentified, last slot). It was later fixed to the one-line `bv.Uint8(k,
  1)` form, matching `systematic.go`'s `k == 0 || a[k-1] != res`
  first-occurrence check via a different, direct-marking encoding (see
  `tasks/lessons.md` #81). The fix was verified by reverting it and
  confirming the regression test (`TestSuccinctUniformWeightsNotStarved`)
  reproduces the exact reported symptom (item 0 selected 0/2,000,000 times)
  before re-applying it — see `papers/REFERENCES.md`'s own entry for this
  package for the citation-level summary.

## Complexity

- **Time**: `New` is `O(n)`. `Draw` is expected `O(1)`: a `rank9` query is
  `O(1)`, and the rejection test only fires on an item's single designated
  boundary slot, so the expected number of retries per call is bounded by
  construction.
- **Space**: succinct in the information-theoretic sense — a bitvector of
  `totalB` bits (`totalB` is `O(n)`, not `O(sum)`) plus the `rank9` index's
  constant-factor overhead over the raw bitvector, versus the `O(n log n)`
  extra bits of a classic alias table. A measured `BenchmarkDraw` over
  `n=10,000` weights ran at **166.8 ns/op, 0 allocs/op** (single-core,
  `go test ./pkg/sampling/solitaire/succinct/... -bench BenchmarkDraw`).
  The shared `BenchmarkLargeDistributions` suite confirms this stays
  roughly flat as `N` grows across distribution shapes: 170.8 ns/op
  (`N=10,000`, uniform) to 269.2 ns/op (`N=1,000,000`, uniform) — far
  below the linear growth a naive scan would show.

## When to Use

Use `Succinct` when memory is the binding constraint and `n` is large
enough that an alias method's `2N`-word tables ([`walkers`](../walkers),
[`vose`](../vose), [`quantized`](../quantized)) are unacceptable — it is
the most space-efficient *exact* sampler in this package, at the cost of
being one of the slower ones (measured well behind `Systematic`'s simpler
plain-array lookup, since `Succinct` pays for a `rank9` query plus
possible rejection retries on every call). Prefer [`systematic`](../systematic)
over `Succinct` when the `O(n)`-word conceptual array it stores directly
is an acceptable space cost in exchange for not needing a rank index at
all. Prefer [`nonsystematic`](../nonsystematic) — the other succinct
variant from the same paper — when the "non-systematic" (randomized slot
assignment) construction's different large-sum/small-sum space profile
suits your weight distribution better. For exact sampling where space is
not the bottleneck, the alias-method family is faster per `Draw`.

## Parameters

`New(weights []uint64, rng urand.Source) *Succinct`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; each weight determines the length of that item's run of marker bits in the underlying bitvector and its fixed-point rejection-test cutoff. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to pick the bit position for the `rank9` query and the Bernoulli accept/reject test. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
