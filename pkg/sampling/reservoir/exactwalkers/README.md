# ExactWalkers Subset Sampling

Exact weighted random sampling without replacement (WRSwR) using Walker's Alias method and rejection sampling. It uses a highly optimized bitvector to keep track of previously sampled items and reject duplicates. This provides extremely fast $O(1)$ draws but performance may degrade if $k$ approaches $N$ due to high rejection rates.

## Concurrency

`Draw()` may be called concurrently with itself on one instance as far as this structure's own state is concerned: its per-call uniqueness-tracking scratch bitvector is pooled (`sync.Pool`) rather than reused from an unsynchronized struct field. That alone does not make concurrent `Draw()` calls safe overall, though - `Draw()` also calls the underlying Walker's-alias sampler and the `urand.Source` supplied to `New`, and none of `pkg/urand`'s own built-in sources are safe for concurrent use. Give each goroutine its own `ExactWalkers` (constructed with its own `urand.Source`) unless the `Source` passed to `New` is externally synchronized.

## Parameters

`New(k int, weights []uint64, rng urand.Source) *ExactWalkers`

- **k** (`int`): the number of items to draw without replacement — every `Draw()` call returns exactly `k` indices. Must satisfy `0 < k <= len(weights)`, or `New` returns `nil`.
- **weights** (`[]uint64`): the per-item integer weights of the whole population, used to build the underlying Walker's-alias table once in `New`. Index-aligned with the indices returned by `Draw()`; a larger weight gives an item a proportionally higher chance of being picked by the alias draw. As `k` approaches `len(weights)`, rejection of already-sampled duplicates becomes more frequent and the sampler falls back to slower linear-scan and uniform-fill tiers.
- **rng** (`urand.Source`): the pluggable random source used for the alias draws, the cumulative-sum fallback, and uniqueness rejection. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
