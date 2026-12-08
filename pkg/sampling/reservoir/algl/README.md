# Algorithm L

Li's Algorithm L for reservoir sampling. It improves upon Algorithm R by generating the number of items to skip before the next insertion, significantly reducing the number of random numbers needed.

The algorithm maintains a running parameter `W` that must shrink multiplicatively, `W := W * exp(log(U)/k)`, on every replacement - never redrawn from scratch - since this monotonic decay is what makes skip distances grow with the stream length `n`.

## Parameters

`New[T any](k int, rng urand.Source) *AlgorithmL[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained at any time, each with equal (`k/n`) inclusion probability once the stream has passed `k` items. A larger `k` gives a larger, lower-variance sample at the cost of more memory; it also means more items must arrive before the skip-counting phase can begin. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used to draw both the skip distance and the replacement index. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
