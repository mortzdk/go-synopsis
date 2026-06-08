# Chao Sampling

Chao Sampling is a streaming-reservoir weighted sampling algorithm that draws exactly $k$ items without replacement while guaranteeing Inclusion Probability Proportional to Size (IPPS).

## Theoretical Foundation

- **Research Paper**: *"A General Purpose Unequal Probability Sampling Plan"* (Biometrika)
- **Author**: **M. T. Chao**
- **Year**: 1982
- **Core Principle**:
  - Automatically initializes the reservoir of size $k$ with the first $k$ elements.
  - Dynamically processes subsequent items in the stream. For each item $i$, it calculates its inclusion probability $p = \frac{k \cdot w_i}{\sum_{j=1}^i w_j}$ (clamped to 1.0).
  - If a random draw falls below $p$, it replaces a uniformly selected existing item in the reservoir.
  - Shuffles the final selection to ensure return uniformity.
- **Complexity**:
  - **Drawing Time**: $O(n)$ worst-case.
  - **Space Complexity**: $O(n)$ to store input weights, with $O(k)$ active reservoir selection overhead.
