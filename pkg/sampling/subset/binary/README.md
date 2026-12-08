# Binary Subset Sampling

Independent subset sampling using a binary tree of probabilities. By pre-calculating the sum of probabilities for each subtree, the sampler can efficiently prune branches where no samples will be drawn, making it significantly faster than a linear scan for sparse distributions.

## Parameters

`New(weights []float64, rng urand.Source) *Binary`

- **weights** (`[]float64`): the per-item inclusion probability $p_i \in [0, 1]$ for each of the `n = len(weights)` items; item $i$ is included in the output of `Draw()` independently with probability $p_i$. The number of items fixes the size of the internal binary tree, and the sum of the weights determines the expected sample size - more or larger weights mean a bigger expected output and more tree branches to traverse per `Draw()` call.
- **rng** (`urand.Source`): the source of randomness used to decide, at each tree node, whether to descend into a branch. A seeded/deterministic source gives reproducible draws (useful for tests), while a higher-quality or hardware-backed source gives better statistical randomness for production use.
