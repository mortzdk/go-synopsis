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

## Parameters

`New(weights []float64, rng urand.Source) *USS`

- **weights** (`[]float64`): the per-item inclusion probability $p_i \in [0, 1]$ for each of the `n = len(weights)` items, given in arbitrary (not necessarily sorted) order; item $i$ is included in the output of `Draw()` independently with probability $p_i$. `New` groups them by power-of-two magnitude into buckets (each within a factor of 2 of the others) and delegates the bucket-level draw to an internal SSS sampler, so the expected cost of each `Draw()` call stays $O(1 + \mu)$ where $\mu$ is the sum of the weights (the expected sample size).
- **rng** (`urand.Source`): the source of randomness used by the delegated SSS sampler and by the final per-item rejection-sampling step that corrects a bucket's uniform representative probability back to the item's actual weight. A seeded/deterministic source gives reproducible draws (useful for tests), while a higher-quality or hardware-backed source gives better statistical randomness for production use.
