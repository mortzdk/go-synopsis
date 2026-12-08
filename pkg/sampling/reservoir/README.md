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
