# Uniform Subset Sampling (USS)

Uniform Subset Sampling (USS) is an independent subset sampling algorithm designed to handle arbitrary (unsorted) weights with optimal time complexity.

## Theoretical Foundation

- **Research Context**: Part of the research on succinct data structures for discrete distributions led by **Kasper Green Larsen** (Aarhus University).
- **Core Principle**:
  - USS handles unsorted weights by grouping them into $L+1$ buckets where the elements in each bucket are within a factor of 2 of each other.
  - Because all elements in bucket $i$ are within a factor of 2 of each other, they are assigned a uniform representative probability $p'_j = 2^{-\text{bucket\_index}}$.
  - Since these representatives are powers of two, they are implicitly sorted, allowing USS to delegate the representative sampling to SSS (Sorted Subset Sampling) in $O(1 + \mu)$ expected time.
  - A final rejection sampling step is performed on the active indices returned by SSS to select elements according to their original weights.
- **Complexity**:
  - **Expected Sampling Time**: $O(1 + \mu)$ where $\mu$ is the expected size of the sampled subset.

## Go Implementation Details

Our Go port features a complete bucketing and bucket-index mapping system matching the C implementation, delegating to the SSS sampler under the hood for $O(1 + \mu)$ expected-time subset draws.
