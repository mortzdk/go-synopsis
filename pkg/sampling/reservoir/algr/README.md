# Algorithm R

Waterman's classic Algorithm R for reservoir sampling. It maintains a reservoir of size $k$ from a stream of $n$ elements. Each element is included with probability $k/n$.

## Parameters

`New[T any](k int, rng urand.Source) *AlgorithmR[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained at any time, each with equal (`k/n`) inclusion probability. A larger `k` gives a larger, lower-variance sample at the cost of more memory. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used to draw the replacement index for every incoming item once the reservoir is full. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
