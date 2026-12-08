# Unsorted Subset Sampling (USS)

Unsorted Subset Sampling (USS) is an independent subset sampling algorithm designed to handle arbitrary (unsorted) weights with optimal time complexity.

## Theoretical Foundation

- **Paper**: *"Efficient Sampling Methods for Discrete Distributions"*
- **Authors**: **Karl Bringmann** and **Konstantinos Panagiotou**
- **Year**: 2016 (preliminary version at ICALP 2012); journal version in Algorithmica, 2017
- **Note**: This package implements the paper's `UnsortedSubsetSampling` problem (hence `USS`); it was previously mislabeled "Uniform Subset Sampling" here and in this package's own doc comment, which has since been corrected to match the paper's name.
- **Core Principle**:
  - USS handles unsorted weights by grouping them into $L+1$ buckets where the elements in each bucket are within a factor of 2 of each other.
  - Because all elements in bucket $i$ are within a factor of 2 of each other, they are assigned a uniform representative probability $p'_j = 2^{-\text{bucket\_index}}$.
  - Since these representatives are powers of two, they are implicitly sorted, allowing USS to delegate the representative sampling to SSS (Sorted Subset Sampling) in $O(1 + \mu)$ expected time.
  - A final rejection sampling step is performed on the active indices returned by SSS to select elements according to their original weights.
- **Complexity**:
  - **Expected Sampling Time**: $O(1 + \mu)$ where $\mu$ is the expected size of the sampled subset.

## Go Implementation Details

Our Go port features a complete bucketing and bucket-index mapping system matching the C implementation, delegating to the SSS sampler under the hood for $O(1 + \mu)$ expected-time subset draws.
