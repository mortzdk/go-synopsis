# Succinct Subset Sampling (SSS)

Succinct Subset Sampling (SSS) is an independent subset sampling algorithm designed for high-performance selection from discrete distributions.

## Theoretical Foundation

- **Paper**: *"Efficient Sampling Methods for Discrete Distributions"*
- **Authors**: **Karl Bringmann** and **Konstantinos Panagiotou**
- **Year**: 2016 (preliminary version at ICALP 2012); journal version in Algorithmica, 2017
- **Note**: This package implements the paper's `SortedSubsetSampling` problem (hence `SSS`).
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

## Parameters

`New(weights []float64, rng urand.Source) *SSS`

- **weights** (`[]float64`): the per-item inclusion probability $p_i \in [0, 1]$ for each of the `n = len(weights)` items; item $i$ is included in the output of `Draw()` independently with probability $p_i$. Callers do not need to pre-sort them - `New` internally sorts a copy in descending order and keeps a reverse-index mapping so results are reported against the original positions. The sum of the weights sets the expected sample size $\mu$, which in turn drives the $O(1 + \mu)$ expected cost of each `Draw()` call.
- **rng** (`urand.Source`): the source of randomness used for bucket selection, the exponential skip-search within an active bucket, and the final rejection-sampling step. A seeded/deterministic source gives reproducible draws (useful for tests), while a higher-quality or hardware-backed source gives better statistical randomness for production use.
