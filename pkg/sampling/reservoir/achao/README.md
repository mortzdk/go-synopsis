# A-Chao

Chao's algorithm for weighted reservoir sampling. It maintains a sample of size $k$ from a stream of items, where each item has an associated weight. It is best suited for scenarios where weights are known to be positive and relative weights represent inclusion probabilities.

## Theoretical Foundation

- **Paper**: *"A General Purpose Unequal Probability Sampling Plan"*
- **Author**: M. T. Chao
- **Year**: 1982
- **Venue**: Biometrika, Vol. 69, No. 3, pp. 653-656
- **Core Principle**: Following the paper's Lemma 1 one-step transition, a new item with weight $w$ is accepted into the fixed-size $k$ reservoir with probability $k \cdot w / S$ (where $S$ is the running weight sum including the new item); on acceptance, a uniformly random reservoir slot is replaced.
- **Note**: `Update` silently discards non-positive weights rather than accepting them, matching the sibling `ares`/`aexpj` samplers; a single negative-weight call would otherwise permanently corrupt the running weight sum `wsum` and make every subsequent item accepted with probability 1.

## Parameters

`New[T any](k int, rng urand.Source) *AChao[T]`

- **k** (`int`): the fixed reservoir size — the number of items retained at any time, each with (approximately) weight-proportional inclusion probability. A larger `k` gives a larger, lower-variance sample at the cost of more memory and a slightly more expensive per-item replacement scan. Must be positive, or `New` returns `nil`.
- **rng** (`urand.Source`): the pluggable random source used for every accept/replace draw. Swap in a fast xorshift/MWC generator for throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
