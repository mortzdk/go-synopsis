# Subset Sampling

`subset` provides algorithms for independent subset sampling. Given a set of elements where each element $i$ has an inclusion probability $p_i$, these algorithms generate a subset by independently deciding whether to include each element.

## Interfaces

- **`Sampler`**: Base interface for subset sampling. Returns a slice of sampled indices.

## Implementations

- **[Linear](linear/README.md)**: A straightforward $O(N)$ linear scan.
- **[Binary](binary/README.md)**: Uses a binary tree of prefix sums.
- **[Exact](exact/README.md)**: Exact weighted random sampling without replacement.
- **[ExactWalkers](exactwalkers/README.md)**: Weighted random sampling without replacement using Walker's alias method and rejection.
- **[SSS](sss/README.md)**: Succinct Subset Sampling.
- **[USS](uss/README.md)**: Uniform Subset Sampling.
