# Binary Subset Sampling

Independent subset sampling using a binary tree of probabilities. By pre-calculating the sum of probabilities for each subtree, the sampler can efficiently prune branches where no samples will be drawn, making it significantly faster than a linear scan for sparse distributions.
