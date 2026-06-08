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
- **[SSS (Succinct Subset Sampling)](sss/README.md)**:
  - **Paper**: *Succinct Data Structures for Discrete Distributions*
  - **Authors**: Kasper Green Larsen et al. (Aarhus University)
  - **Performance**: Preprocesses elements by dividing weights into power-of-two blocks, achieving $O(1 + \mu)$ expected sampling time where $\mu$ is the expected sample size.
- **[USS (Uniform Subset Sampling)](uss/README.md)**:
  - **Performance**: Groups unsorted weights into buckets within a factor of 2 of each other and delegates sampling to SSS, achieving $O(1 + \mu)$ expected time.
- **[Poisson](poisson/)**: An approximate Bernoulli trial sampler.

### 2. Fixed-Size Samplers (Offline Reservoir Sampling without Replacement)
Draws exactly $k$ unique indices without replacement based on their weights in a non-streaming setting.

- **[RSTree (RS-Tree Reservoir Tree)](rstree/README.md)**:
  - **Paper**: *Reservoir Sampling in a Non-Streaming Environment*
  - **Authors**: Kasper Eenberg, Morten Nygaard, and Kasper Green Larsen (Aarhus University, MADALGO)
  - **Performance**: Groups weights into power-of-two buckets and constructs a bottom-up binary sum tree. Achieve **$O(k \log n)$** drawing time by updating sum paths dynamically, and restores the tree in $O(k \log n)$ time, making consecutive draws extremely fast.
- **[Exact](exact/README.md)**: Exact weighted random sampling using a binary tree of sums.
- **[ExactWalkers](exactwalkers/README.md)**: Uses Walker's Alias method and rejection sampling.
- **[Efraimidis (A-Res)](efraimidis/)**: Implementing the classic Efraimidis-Spirakis weighted sampling without replacement.
- **[Chao](chao/)**: Offline weighted random sampler.
- **[Systematic](systematic/README.md)**:
  - **Paper**: *On the Theory of Systematic Sampling, II*
  - **Authors**: William G. Madow (1949)
  - **Performance**: Performs stratified PPS systematic selection with recursive certainty unit extraction to prevent duplicates, drawing exactly $k$ items in $O(n)$ expected time.
