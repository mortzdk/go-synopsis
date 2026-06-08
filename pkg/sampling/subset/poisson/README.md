# Poisson (Skipping) Sampling

Poisson Sampling is an extremely high-performance approximate Bernoulli trial subset sampler designed for sparse environments where the expected sample size is small compared to the total population.

## Theoretical Foundation

- **Core Concept**:
  - In a standard Bernoulli trial-based subset sampler, we must scan all $N$ elements and toss a coin for each, taking $O(N)$ time.
  - If the sum of probabilities $\lambda = \sum p_i$ (the expected sample size) is very small relative to $N$, most coins will result in failure.
  - According to **Le Cam's Theorem**, the sum of independent Bernoulli trials can be approximated by a Poisson distribution with parameter $\lambda = \sum p_i$.
  - Instead of a full $O(N)$ scan, the Poisson sampler draws the actual sample size $S \sim \text{Poisson}(\lambda)$ in $O(1)$ time using Knuth's algorithm (or a Gaussian approximation for large $\lambda$).
  - It then draws exactly $S$ unique elements using **Walker's Alias Method** and a bitvector tracking duplicate selections in $O(S)$ expected time.
- **Complexity**:
  - **Drawing Time**: $O(S)$ expected time (where $S \sim \text{Poisson}(\lambda)$), avoiding $O(N)$ completely for sparse datasets.
  - **Space Complexity**: $O(n)$ space for Alias tables.
