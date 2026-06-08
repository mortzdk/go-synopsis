# Succinct Subset Sampling (SSS)

Succinct Subset Sampling (SSS) is an independent subset sampling algorithm designed for high-performance selection from discrete distributions.

## Theoretical Foundation

- **Research Context**: Part of the research on succinct data structures for discrete distributions led by **Kasper Green Larsen** (Aarhus University).
- **Core Principle**: 
  - SSS requires that weights are sorted in descending order.
  - It partitions the sorted weights into power-of-two blocks $[2^k, 2^{k+1}-1]$. Since the weights are sorted, the first element of each block $p_{2^k}$ acts as a mathematical upper bound for all elements in that block.
  - SSS calculates representative bucket probabilities $Q[i] = 1 - (1 - p_{2^i})^{\text{bucket\_size}}$ and draws active buckets first.
  - Inside each active bucket, it utilizes an exponential skip-based method to find sample candidates and applies final rejection sampling.
- **Complexity**: 
  - **Expected Sampling Time**: $O(1 + \mu)$ where $\mu$ is the expected size of the sampled subset.

## Go Implementation Details

Our Go port features:
1. **Arbitrary Input Support**: An elegant descending-sort and reverse-lookup mapping pre-step, allowing the sampler to be run on arbitrary unsorted datasets while preserving the strict mathematical invariants of SSS.
