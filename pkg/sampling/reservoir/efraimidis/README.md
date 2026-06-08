# Efraimidis-Spirakis (A-Res) Sampling

Efraimidis-Spirakis Sampling (often referred to as **A-Res**) is the foundational algorithm for weighted random sampling with a reservoir (sampling without replacement of size $k$).

## Theoretical Foundation

- **Research Paper**: *"Weighted Random Sampling with a Reservoir"* (Information Processing Letters)
- **Authors**: **Pavlos S. Efraimidis** and **Paul G. Spirakis**
- **Year**: 2006
- **Core Principle**:
  - For each element $i$ with weight $w_i$, a random number $u_i \sim U(0, 1)$ is generated.
  - An exponential key is computed as $k_i = u_i^{1/w_i}$.
  - To prevent numerical underflow and enhance precision, the key calculation is performed in logarithmic space as:
    $$k_i' = \frac{\ln(u_i)}{w_i}$$
  - The $k$ elements with the largest keys (closest to $0$, i.e. least negative) are selected for the sample.
- **Complexity**:
  - **Drawing Time**: $O(n \log n)$ worst-case using standard slice sorting.
  - **Space Complexity**: $O(n)$ space to store the generated keys.
