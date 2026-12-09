# Nonsystematic (Bringmann & Larsen Non-Systematic Succinct Sampling)

Exact sampling from a discrete distribution using the "non-systematic"
succinct construction from the same paper as [`succinct`](../succinct),
splitting into two code paths — a plain-weight large-sum case and a
bitvector-compressed small-sum case — so that overall redundancy over the
information-theoretic minimum stays down to a single bit, while `Draw()`
still runs in expected `O(1)` time. See the top-level
[`solitaire` README](../README.md#concepts) for what "non-systematic"
actually means in this paper (it is about whether `Draw()` may read the
original weights, not about how slots are assigned - see the note below).

## Theoretical Foundation

- **Paper**: "Succinct Sampling from Discrete Distributions"
- **Authors**: Karl Bringmann and Kasper Green Larsen
- **Year**: 2013
- **Venue**: ACM STOC 2013
- **Core Principle**: The paper distinguishes a "large sum" condition `(*)`
  (`sum >= 2^(w-c-1)*n`, for word width `w` and a tunable precision `c`)
  from the complementary "small sum" case. In the large-sum case, weights
  are stored plainly (`w`-bit words) and `Draw()` picks a uniform item index
  then accepts it directly with probability `weight/2^w` via a single
  Bernoulli test — no conceptual array or rank structure needed at all. In
  the small-sum case, each weight is compressed to either `w` or `w-c` bits
  (flagged by a 1-bit-per-item indicator bitvector with its own rank index)
  and sampling proceeds via the same conceptual-array-plus-rank-query
  scheme as `succinct`, including the same fixed, in-order boundary-marker
  bitvector construction - "non-systematic" here does not mean slots are
  placed differently. What makes this case non-systematic, in the paper's
  own terms (see the top-level [`solitaire` README](../README.md#concepts)),
  is that `Draw()` is not given read access to the original weights at all,
  only to whatever `New()` encoded into this structure's own output; this
  compressed `w`/`w-c`-bit representation is that encoding; a systematic
  structure like `succinct` instead keeps a reference to the caller's
  weights and is allowed to read it directly at `Draw()` time.
- **Note**: This package shares a real, two-part correctness history with
  `succinct`, worth being explicit about. `succinct.go`'s "is this slot an
  item's first occurrence" off-by-one (`bv.Uint8(k+1, 1)` instead of
  `bv.Uint8(k, 1)`) was found and fixed first (`tasks/lessons.md` #76, #81).
  Both files build their marker bitvector identically
  (`offset += ...; bv.SetUint8(offset, 1, 1)` per item, in the same
  fixed-point-conversion change) and this file's own doc comment explicitly
  calls its small-sum `acceptCutoff` scheme "identical in spirit to
  systematic.go/succinct.go's acceptCutoff" — yet `nonsystematic.go`'s
  small-sum `Draw()` branch retained the exact same `bBv.Uint8(k+1, 1)`
  bug, unnoticed because it had no dedicated uniform-weights regression
  test at the time. A later documentation-review pass, reading both
  `Draw()` implementations side by side to describe them accurately,
  spotted the identical wrong-looking expression and confirmed it
  reproduced the same symptom (item 0 selected 0/2,000,000 times under
  uniform weights) before fixing it to `bBv.Uint8(k, 1)` (see
  `tasks/lessons.md` #83). The fix is covered by three regression tests in
  `nonsystematic_correctness_test.go`:
  `TestNonsystematicLargeSumInclusionProbability` and
  `TestNonsystematicSmallSumInclusionProbability` (inclusion probability
  matches true weight share on each of the two code paths) and
  `TestNonsystematicUniformWeightsNotStarved` (the dedicated regression
  case for the fixed bug, verified load-bearing the same way as
  `succinct`'s: reverting the fix reproduces the exact 0/2,000,000
  symptom).

## Complexity

- **Time**: `New` is `O(n)`. `Draw` is expected `O(1)` on both branches:
  the large-sum path is a single Bernoulli test per uniform index draw with
  no rank query at all; the small-sum path mirrors `succinct`'s expected-`O(1)`
  rank-plus-rejection scheme, including (see `succinct`'s own README for the
  fuller argument) decoding each rejection-test cutoff on demand in `Draw`
  from the already-compressed `weights` bitvector, rather than caching it a
  second time in a separately-owned `[]uint64` — a cache that would
  duplicate exactly the per-item redundancy this compressed representation
  exists to avoid. Both the `bBv` boundary-slot check and the `iBv`
  large/small-item check read their bit through the `Bitvector` interface's
  `Uint8` method, like every other bitvector access in this package, even
  though `bRank.Rank(k+1)`/`iRank.Rank(res)` happen to load the same
  underlying word internally; a version of this file existed briefly that
  instead read those bits directly off each bitvector's backing `[]uint64`
  to skip that nominally redundant fetch, but it was reverted for the same
  reason as `succinct`'s equivalent change (see its README) - going around
  the shared `Bitvector` abstraction isn't worth the coupling for a
  narrowly-scoped speedup. Measured single-core `BenchmarkDraw`
  (`n=10,000`, small-sum/compressed path): roughly **90-92 ns/op, 0 allocs/op**.
  Measured single-core `BenchmarkDrawLargeSum` (`n=16`, weights chosen to
  satisfy condition `(*)`, large-sum path): **~564-568 ns/op, 0 allocs/op**
  — this path's amortized cost is `2^w / weight` expected retries per
  accepted draw, so it is fast only when per-item weights are a large
  fraction of `2^w`; the benchmark's weights (`1<<58` out of `2^64`)
  deliberately sit far enough below that to need roughly 64 retries per
  successful draw, illustrating the cost rather than a typical case. The
  shared `BenchmarkLargeDistributions` suite (small-sum path, since none of
  its four distributions trigger condition `(*)`) shows the small-sum
  path's cost growing sub-linearly with `N`: 90.69 ns/op (`N=10,000`,
  uniform) to roughly 148-152 ns/op (`N=1,000,000`, uniform).
- **Space**: `O(n)` bits of actual weight storage (`w` or `w-c` bits per
  item, chosen per item) plus, in the small-sum case, two `rank9` indexes
  over `O(n)`-bit marker bitvectors — the same succinct, single-redundant-bit
  profile as `succinct`, just split across two regimes instead of one.
  Measured on `BenchmarkLargeDistributions`, uniform distribution (small-sum
  path): **76,312 bytes** at `N=10,000` and **7,594,120 bytes** at
  `N=1,000,000` — scales linearly with `n` at roughly 7-8 bytes/item (the
  `w`/`w-c`-bit compressed weight storage itself, not a redundant cache on
  top of it).

## When to Use

Use `Nonsystematic` over [`succinct`](../succinct) when your weight
distribution is likely to trigger the large-sum condition `(*)` (a few
items with substantial weight relative to `n`), since that path skips the
rank-index construction and bitvector entirely in favor of a flat weight
array and a single Bernoulli test. For small-sum distributions, the two
packages have the same asymptotic profile and differ only in constant
factors from systematic vs. non-systematic slot assignment; pick whichever
one's measured `Draw` cost is lower for your actual weight shape, since
neither dominates the other unconditionally. As with `succinct`, prefer
the alias-method family ([`walkers`](../walkers), [`vose`](../vose),
[`quantized`](../quantized)) when space is not the binding constraint, and
prefer [`systematic`](../systematic) when its plain `O(n)`-word array
(no rank index) is an acceptable space/time tradeoff.

## Parameters

`New(weights []uint64, rng urand.Source) *Nonsystematic`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; the ratio of `sum(weights)` to `n` decides at construction time whether `New` takes the large-sum (flat weight array) or small-sum (rank-indexed bitvector) internal path. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` for its Bernoulli accept/reject test. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
