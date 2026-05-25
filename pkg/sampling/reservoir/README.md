# Reservoir Sampling

`reservoir` provides high-performance algorithms for sampling from a data stream of unknown length. It supports both unweighted and weighted reservoir sampling.

## Interfaces

- **`Sampler[T any]`**: Base interface for unweighted reservoir sampling.
- **`WeightedSampler[T any]`**: Interface for weighted reservoir sampling where items arrive with an associated weight.

## Implementations

### Unweighted Algorithms
- **[Algorithm R](algr/README.md)**: Waterman's classic algorithm.
- **[Algorithm L](algl/README.md)**: Li's optimized algorithm that skips items in $O(1)$ time, requiring fewer random numbers.

### Weighted Algorithms
- **[A-Chao](achao/README.md)**: Chao's algorithm for weighted reservoir sampling.
- **[A-Res](ares/README.md)**: Efraimidis and Spirakis's algorithm using keys and a priority queue.
