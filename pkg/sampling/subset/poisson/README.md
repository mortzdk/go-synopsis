# Poisson (Skipping) Sampling

Poisson Sampling is an extremely high-performance approximate Bernoulli trial subset sampler designed for sparse environments where the expected sample size is small compared to the total population.

## Theoretical Foundation

- **Core Concept**:
  - In a standard Bernoulli trial-based subset sampler, we must scan all $N$ elements and toss a coin for each, taking $O(N)$ time.
  - If the sum of probabilities $\lambda = \sum p_i$ (the expected sample size) is very small relative to $N$, most coins will result in failure.
  - According to **Le Cam's Theorem**, the sum of independent Bernoulli trials can be approximated by a Poisson distribution with parameter $\lambda = \sum p_i$.
  - Instead of a full $O(N)$ scan, the Poisson sampler draws the actual sample size $S \sim \text{Poisson}(\lambda)$ in $O(1)$ time using Knuth's algorithm (or a Gaussian approximation for large $\lambda$).
  - It then draws exactly $S$ unique elements using **Walker's Alias Method** and a bitvector tracking duplicate selections in $O(S)$ expected time.
  - Conditioning the independent-Bernoulli joint distribution on a fixed total count $S=s$ shows the correct selection weight for the Alias method is each item's **odds** $w_i/(1-w_i)$, not its raw weight $w_i$: for any two same-size inclusion sets $A, A'$, $P(A \mid S=s) / P(A' \mid S=s) = \prod_{i \in A} \frac{w_i}{1-w_i} \big/ \prod_{i \in A'} \frac{w_i}{1-w_i}$. Items with $w_i \geq 1$ are certainties (the odds diverge) and are always included rather than drawn.
- **Complexity**:
  - **Drawing Time**: $O(S)$ expected time (where $S \sim \text{Poisson}(\lambda)$), avoiding $O(N)$ completely for sparse datasets.
  - **Space Complexity**: $O(n)$ space for Alias tables.
- **Accuracy caveat**: even with the odds correction above, $S \sim \text{Poisson}(\lambda)$ is itself only an approximation to the true Poisson-Binomial distribution of the independent-Bernoulli sum, with Le Cam's theorem bounding that approximation's error in terms of $\sum w_i^2$. This bound is small, and empirical accuracy is correspondingly tight, only when individual weights $w_i$ are small - the "sparse environments" this sampler is designed for. For weight distributions with several large (non-small) individual weights, expect visibly larger empirical error than an exact Bernoulli-trial sampler (e.g. `linear`, `binary`); fall back to an exact sampler if tight per-item accuracy is required outside the sparse regime.

## Parameters

`New(weights []float64, rng urand.Source) *Poisson`

- **weights** (`[]float64`): the per-item inclusion probability $p_i \in [0, 1]$ for each of the `n = len(weights)` items. Their sum $\lambda$ is the expected total sample size and drives how many "non-certain" items get built into the internal Walker's-alias table; weights at or above `1 - 1e-9` are treated as certainties and always included in every `Draw()` rather than being passed through the odds transform. Lots of small weights relative to `n` (the "sparse" case this sampler targets) keep draws fast and accurate; a mix with several large individual weights increases the approximation error relative to an exact sampler like `linear` or `binary`.
- **rng** (`urand.Source`): the source of randomness used both to draw the random sample count $S \sim \text{Poisson}(\lambda)$ and to drive the underlying alias-method draws. A seeded/deterministic source gives reproducible draws (useful for tests), while a higher-quality or hardware-backed source gives better statistical randomness for production use. It is not safe for concurrent use unless the supplied `Source` itself is externally synchronized (see Concurrency below).

## Concurrency

`Draw()` may be called concurrently with itself on one instance as far as this structure's own state is concerned: its per-call uniqueness-tracking scratch bitvector is pooled (`sync.Pool`) rather than reused from an unsynchronized struct field. That alone does not make concurrent `Draw()` calls safe overall, though - `Draw()` also calls the underlying Walker's-alias sampler and the `urand.Source` supplied to `New`, and none of `pkg/urand`'s own built-in sources are safe for concurrent use. Give each goroutine its own `Poisson` (constructed with its own `urand.Source`) unless the `Source` passed to `New` is externally synchronized.
