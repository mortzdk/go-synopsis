# ExactWalkers Subset Sampling

Exact weighted random sampling without replacement (WRSwR) using Walker's Alias method and rejection sampling. It uses a highly optimized bitvector to keep track of previously sampled items and reject duplicates. This provides extremely fast $O(1)$ draws but performance may degrade if $k$ approaches $N$ due to high rejection rates.

## Concurrency

`Draw()` may be called concurrently with itself on one instance as far as this structure's own state is concerned: its per-call uniqueness-tracking scratch bitvector is pooled (`sync.Pool`) rather than reused from an unsynchronized struct field. That alone does not make concurrent `Draw()` calls safe overall, though - `Draw()` also calls the underlying Walker's-alias sampler and the `urand.Source` supplied to `New`, and none of `pkg/urand`'s own built-in sources are safe for concurrent use. Give each goroutine its own `ExactWalkers` (constructed with its own `urand.Source`) unless the `Source` passed to `New` is externally synchronized.
