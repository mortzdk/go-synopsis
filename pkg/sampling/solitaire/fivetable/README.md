# FiveTable (Marsaglia's 5-Table Method)

Exact `O(1)` discrete sampling that trades memory for a branch-only draw path:
weights are quantized to 30-bit fixed-point probabilities and split, digit by
digit in base 64, across five flat lookup tables, so `Draw()` resolves to a
single random 30-bit index, at most four comparisons, and one table lookup
with no multiplication, division, or floating-point arithmetic at all.

## Theoretical Foundation

- **Paper**: "Fast Generation of Discrete Random Variables"
- **Authors**: George Marsaglia, Wai Wan Tsang, and Jingbo Wang
- **Year**: 2004
- **Venue**: Journal of Statistical Software, Vol. 11, Iss. 3
- **Core Principle**: Scale each item's probability to a 30-bit integer so
  the probabilities sum to exactly `2^30`, then write each probability `m`
  in base 64 as five 6-bit digits (`dg(m, 1..5)`). Build five tables
  (`aa`..`ee`), one per digit position, where table `k` gets `dg(m, k)`
  entries equal to the item's index for every item `m`. Four running
  thresholds (`t1..t4`) partition the 30-bit random draw space by table, so
  `Draw()` draws one 30-bit integer, walks at most four `if`-comparisons to
  find which table it falls in, shifts off the consumed bits, and indexes
  directly - no alias/cutoff pair, no fallback comparison.
- **Note**: This package's `Draw()` is a verbatim port of the paper's own C
  listing (`if(j<t1) return AA[j>>24];`, ...), including the 30-bit
  precision and base-64-digit construction (see
  `papers/REFERENCES.md`). The 30-bit quantization means weight ratios are
  only reproduced to roughly `2^-30` precision, not exactly, which is why
  `New` redistributes the rounding remainder onto the last item's
  probability after scaling.

## Complexity

- **Time**: `New` is `O(n)` to scale weights and partition digits into the
  five tables; the total number of table entries is the sum of each item's
  five base-64 digits, which is **not** bounded by `O(n)` in general (see
  "When to Use" below). `Draw()` is `O(1)`: one `rng.Uint64()` call, up to
  four integer comparisons, and one slice index.
- **Space**: `O(sum of digits)`, not a fixed `O(n)` or `2N` - measured at
  roughly 267-354 bytes/item for 10,000 items (varying by distribution),
  132-360 bytes/item for 100,000 items, and 260 bytes/item for 1,000,000
  uniform items (see below). This is table-entry space, substantially more
  than the two-word-per-item footprint of the alias-method packages in
  this directory, and it does not shrink predictably with scale.

## When to Use

Measured via `go test ./pkg/sampling/solitaire/... -bench BenchmarkLargeDistributions`
(`-benchtime=1s`, one consistent run across uniform/skewed/zipf/sparse
weights): at `N=10,000`, `FiveTable.Draw()` ran 10.17-26.60 ns/op depending
on distribution, versus `walkers` (9.28-18.67 ns/op) and `vose` (6.94-15.59
ns/op) over the same inputs - comparable or somewhat slower at this size.
Its measured `Space()` was **3,400,140 bytes for 10,000 uniform items**
(340 bytes/item) versus 160,048 bytes (16 bytes/item) for `walkers`/`vose`
- over 20x more memory. The gap does not shrink at scale: at `N=100,000`,
measured space ranged from 13,228,392 bytes (sparse, 132 bytes/item) to
36,000,120 bytes (uniform, 360 bytes/item), and at `N=1,000,000` uniform it
was 260,000,400 bytes (260 bytes/item) - versus a constant 16 bytes/item
for `walkers`/`vose` at every size. This happens because the per-digit
table-entry count depends on each item's quantized probability's base-64
digits, not on `n` directly, so low-probability items can still contribute
many entries to the lower-order (`cc`/`dd`/`ee`) tables regardless of how
many items there are in total.

Prefer `FiveTable` only when the branch-only, multiplication-free draw path
itself matters (e.g. hardware without a fast integer multiply, or when
avoiding `bits.Mul64` specifically is a goal) and the resulting multi-hundred-
KB-to-hundred-MB table size for realistic `n` is acceptable. For
general-purpose exact `O(1)` sampling with compact and size-predictable
`2N`-word tables, prefer [`walkers`](../walkers), [`vose`](../vose), or
[`quantized`](../quantized) (the fixed-point, floating-point-free alias
variant) - all three measured faster on average and dramatically smaller
and more predictable in this benchmark. [`guidetable`](../guidetable) and
[`systematic`](../systematic) are also more memory-predictable (12-24
bytes/item, `O(n)`) alternatives when table size must scale linearly
with `n`.

## Parameters

`New(weights []uint64, rng urand.Source) *FiveTable`

- **weights** (`[]uint64`): the per-item, unnormalized weights of the discrete distribution to sample from. Item `i` is drawn with probability `weights[i] / sum(weights)`; each weight is quantized to a 30-bit fixed-point probability before being split across the five base-64-digit tables. The slice must be non-empty and sum to a non-zero value, or `New` returns `nil`. Note that items with very small relative weight can still contribute disproportionately many table entries (see "Space" above), so the mix of weights, not just `n`, drives memory use.
- **rng** (`urand.Source`): the pluggable random source used by `Draw()` to produce the 30-bit index into the five tables. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, deterministic source to make draws reproducible in tests.
