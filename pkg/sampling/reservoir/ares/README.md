# A-Res

Efraimidis and Spirakis's A-Res algorithm for weighted reservoir sampling. It assigns a random key $U^{1/w}$ to each item and maintains the $k$ items with the largest keys using a min-heap.

## Parameters

`New[T any](k int, rng urand.Source) *ARes[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained in the min-heap at any time, each with (approximately) weight-proportional inclusion probability. A larger `k` gives a larger, lower-variance sample at the cost of more memory and a slightly more expensive heap replace on each accepted item. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used to draw each item's exponential key. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
