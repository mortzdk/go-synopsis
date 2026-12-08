# Reservoir Sampling

`reservoir` provides high-performance algorithms for streaming (online) and non-streaming (offline) reservoir sampling.

## Interfaces

- **`OnlineSampler[T any]`**: Interface for online/streaming unweighted reservoir sampling.
  ```go
  type OnlineSampler[T any] interface {
      Update(item T)
      Draw() []T
      Reset()
  }
  ```
- **`OnlineWeightedSampler[T any]`**: Interface for online/streaming weighted reservoir sampling.
  ```go
  type OnlineWeightedSampler[T any] interface {
      Update(item T, weight float64)
      Draw() []T
      Reset()
  }
  ```
- **`OfflineSampler`**: Interface for offline (non-streaming) reservoir sampling.
  ```go
  type OfflineSampler interface {
      Draw() []uint64
      Space() uint64
  }
  ```

## Implementations

### 1. Online/Streaming Samplers
- **[Algorithm R](algr/README.md)**: Waterman's classic streaming algorithm.
- **[Algorithm L](algl/README.md)**: Li's optimized streaming algorithm that skips items in $O(1)$ time, requiring fewer random numbers.
- **[Algorithm Z](vitterz/README.md)**: Vitter's skip-count/rejection-acceptance streaming algorithm.
- **[A-Chao](achao/README.md)**: Chao's streaming weighted reservoir sampler.
- **[A-Res](ares/README.md)**: Efraimidis and Spirakis's streaming weighted reservoir sampler using exponential keys and a priority queue.
- **[A-ExpJ](aexpj/README.md)**: Efraimidis and Spirakis's jump-ahead variant of A-Res, skipping rejected items without drawing a key for each one.
- **[VarOpt_k](varopt/README.md)**: Cohen, Duffield, Kaplan, Lund & Thorup's variance-optimal weighted reservoir sampler.

### 2. Offline Samplers (Migrated from Subset)
- **[RSTree](rstree/README.md)**: High-performance sum-path tree reservoir sampler in $O(k \log n)$ time.
- **[Exact](exact/README.md)**: Exact weighted random sampling using a binary tree of sums.
- **[ExactWalkers](exactwalkers/README.md)**: Walkers Alias method with rejection.
- **[Efraimidis](efraimidis/README.md)**: Logarithmic key sorting without replacement.
- **[Chao](chao/README.md)**: Offline IPPS reservoir sampler.
- **[Systematic](systematic/README.md)**: PPS systematic sampler with certainty units extraction.

## Parameters

The `New(...)` constructors across this package's implementations share a common shape:

- **k** (`int`): the target sample/reservoir size for every sampler in this package — the number of items retained (online samplers) or drawn (offline samplers). Must be a positive integer, and for offline samplers must not exceed the population size, or construction returns `nil`. A larger `k` gives a larger, more representative (lower-variance) sample at the cost of more memory and, for most algorithms here, more per-item work; a smaller `k` is cheaper but noisier.
- **weights** (`[]float64` or `[]uint64`, offline samplers only): the per-item weights of the whole population to sample from. `chao`, `efraimidis`, `exact`, `exactwalkers`, `rstree`, and `systematic` all take this slice directly in `New`, index-aligned with the indices the sampler later returns from `Draw()`. An item's weight controls its relative probability of inclusion (for these algorithms, inclusion probability is driven by the item's share of the total weight). The online weighted samplers (`achao`, `aexpj`, `ares`, `varopt`) instead take a `weight` argument per item on each `Update` call rather than in `New`, since their population is an open-ended stream rather than a fixed slice known up front.
- **rng** (`urand.Source`): the pluggable random source every sampler in this package takes instead of instantiating its own randomness. Swap in a fast xorshift/MWC generator for raw throughput, a hardware source (e.g. RDRAND) for stronger randomness guarantees, or a seeded, predictable source to make sampling runs reproducible in tests.
