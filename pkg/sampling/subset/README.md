# Subset & Offline Reservoir Sampling

The `subset` package provides high-performance algorithms for independent subset sampling (Bernoulli trial-based) and offline reservoir sampling (fixed-size sampling without replacement).

## Interfaces

- **`Sampler`**: The base interface for subset and offline reservoir samplers. Returns a slice of drawn indices.
  ```go
  type Sampler interface {
      Draw() []uint64
      Space() uint64
  }
  ```

## Implementations & Theoretical Foundations

### 1. Independent Subset Sampling (Bernoulli Trial-Based)
Each element $i$ is selected independently with its native probability $p_i \in [0, 1]$.

- **[Linear](linear/README.md)**: A straightforward $O(N)$ linear scan.
- **[Binary](binary/README.md)**: Uses a binary tree of prefix sums.
- **[SSS (Sorted Subset Sampling)](sss/README.md)**:
  - **Paper**: *Efficient Sampling Methods for Discrete Distributions*
  - **Authors**: Karl Bringmann and Konstantinos Panagiotou (2016/2017)
  - **Performance**: Preprocesses elements by dividing weights into power-of-two blocks, achieving $O(1 + \mu)$ expected sampling time where $\mu$ is the expected sample size.
- **[USS (Unsorted Subset Sampling)](uss/README.md)**:
  - **Performance**: Groups unsorted weights into buckets within a factor of 2 of each other and delegates sampling to SSS, achieving $O(1 + \mu)$ expected time.
- **[Poisson](poisson/)**: An approximate Bernoulli trial sampler.

Fixed-size sampling without replacement (RSTree, Exact, ExactWalkers, Efraimidis/A-Res, Chao, Systematic) lives in [`pkg/sampling/reservoir`](../reservoir/README.md), not in this package.
