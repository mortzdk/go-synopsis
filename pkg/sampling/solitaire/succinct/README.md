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
  extra bits of a classic alias table. `New` keeps a reference to the
  caller's own `weights` slice and decodes each rejection-test cutoff from
  it on demand in `Draw`, rather than precomputing and separately owning a
  full `[]uint64` of per-item cutoffs — the latter is measurably faster per
  call (no float64 work on the hot path) but duplicates an `O(n)`-*word*
  array on top of the `O(n)`-*bit* structure that is this type's entire
  reason to exist, which defeats its own succinctness claim far more than
  it's worth; see the type's doc comment for the fuller argument and why
  this package's own reference implementation (`succinct.c`) makes the same
  choice. Measured on the `BenchmarkLargeDistributions` suite, uniform
  distribution: **3,320 bytes** at `N=10,000` and **312,696 bytes** at
  `N=1,000,000` — space grows linearly with `n` at roughly **2.5 bits per
  item**, genuinely succinct, not the `~8 bytes/item` a cached cutoff array
  would add on top. `Draw` cost grows correspondingly (sub-linearly in `n`,
  from the `rank9` query and the on-demand cutoff decode): **61.82 ns/op**
  (`N=10,000`) to **135.8 ns/op** (`N=1,000,000`), both 0 allocs/op. A
  standalone `BenchmarkDraw` over `n=10,000` weights runs at roughly
  **65-67 ns/op, 0 allocs/op** (single-core,
  `go test ./pkg/sampling/solitaire/succinct/... -bench BenchmarkDraw`). The
  "is `k` an item's designated boundary slot" check reads that bit through
  the `Bitvector` interface's `Uint8` method, the same as every other
  bitvector access in this package, even though `rank9.Rank(k+1)` happens to
  load the same underlying word internally; a version of this file existed
  briefly that instead read the bit directly off the bitvector's backing
  `[]uint64` to skip that nominally redundant fetch, saving roughly 20-27%
  of `Draw`'s cost, but it was reverted - going around the shared
  `Bitvector` abstraction for one read couples this file to
  `wordvector.Wordvector`'s specific bit layout for a modest, narrowly-scoped
  win that isn't worth that coupling.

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
