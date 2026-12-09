# Solitaire Sampling

`solitaire` provides high-performance algorithms for sampling from a discrete distribution. Given a set of weights $w_1, w_2, \dots, w_n$, these algorithms allow drawing an index $i$ with probability $p_i = \frac{w_i}{\sum w_j}$.

## Concepts

The **Type** column below separates two independent distinctions worth
being explicit about, since package names alone don't make either one
obvious.

**Exact vs. Approximate.** Every implementation except [`additive`](./additive/README.md)
draws index $i$ with probability *exactly* $w_i / \sum w_j$ (to within
floating/fixed-point precision). `Additive` instead quantizes the
distribution into a flat table of `ceil(1/epsilon)` slots up front
(Marsaglia, 1963) — `Draw()` becomes a single table lookup with no search
or rejection loop at all, at the cost of a small, tunable, bounded
rounding error (at most roughly `epsilon` per item) instead of an exact
match to the true distribution.

**Systematic vs. Non-systematic.** This is Bringmann & Larsen's (2013)
own terminology for [`systematic`](./systematic/README.md),
[`succinct`](./succinct/README.md), and [`nonsystematic`](./nonsystematic/README.md),
and it is *not* about whether slot placement is randomized — all three
place items' conceptual slots in the same fixed, in-order, deterministic
way. The distinction the paper actually draws is about **what the query
algorithm is allowed to read**:

- In the **systematic case** (`systematic`, `succinct`), the original
  weights remain read-only and available at `Draw()` time, so the
  structure's redundancy is measured only in *extra* bits on top of that
  input — it is not charged for the input itself. Both packages exploit
  this: `systematic` keeps a flat `O(n)`-word conceptual array, `succinct`
  instead keeps only a bitvector-plus-rank-index marking that array's
  boundaries and a reference to the caller's own weights slice, decoding
  each item's rejection-test fraction from it on every `Draw()` call
  rather than caching it — see [`succinct`](./succinct/README.md)'s own
  README for why that specific tradeoff was chosen over a faster,
  separately-owned cache.
- In the **non-systematic case** (`nonsystematic`), the query algorithm is
  *not* given access to the original weights at all — only to whatever
  the preprocessing step encoded into the structure's own output. The
  structure must therefore be fully self-contained: `nonsystematic`
  compresses each weight into its own bit-packed representation (`w` or
  `w-c` bits per item, per the paper's large-sum/small-sum split) rather
  than retaining any reference to the caller's slice, because the paper's
  own model does not allow it to.

This is a genuine, proven separation, not an implementation detail: the
paper shows a non-systematic structure can reach a single bit of
redundancy over the information-theoretic minimum (Theorem 1.4), a bound
proved impossible to reach for *any* systematic structure (Theorem 1.2).
`succinct`, despite being "succinct" in name, is still bound by the
weaker systematic-case trade-off precisely because it is allowed to (and
does) lean on read access to the caller's own weights.

## Implementations

All algorithms are implemented in their own subpackages and follow a standard `New(weights, ...urand.Source)` constructor pattern.

| Implementation | Package | Type | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **FiveTable** | [`fivetable`](./fivetable/README.md) | Exact | $O(1)$ | **Variable**, not $O(N)$ fixed — measured ~260-720 bytes/item, depends on quantized-weight digit counts, not just $N$ | Marsaglia's 5-table method (30-bit precision); among the fastest exact methods for tiny $N$, but memory is unpredictable at scale — see [`fivetable`](./fivetable/README.md#when-to-use) for measured sizes. |
| **Walkers** | [`walkers`](./walkers/README.md) | Exact | $O(1)$ | $2N$ | Classic Alias Method. Extremely fast, tied with Vose/Quantized. |
| **Vose** | [`vose`](./vose/README.md) | Exact | $O(1)$ | $2N$ | Vose's Alias Method. Highly stable $O(N)$ linear construction. |
| **Quantized** | [`quantized`](./quantized/README.md) | Exact | $O(1)$ | $2N$ (uint32 tables) | Vose's Alias Method with fixed-point quantized weights; floating-point-free `Draw()`. |
| **GuideTable** | [`guidetable`](./guidetable/README.md) | Exact | $O(1)$ avg | $2N$ | Guide Table Method (Chen & Asau). Fast average search. |
| **Systematic** | [`systematic`](./systematic/README.md) | Exact | $O(1)$ expected | $O(N)$ | Systematic sampling (Bringmann & Larsen). |
| **Succinct** | [`succinct`](./succinct/README.md) | Exact | $O(1)$ expected | Succinct | Space-efficient systematic sampling. |
| **Nonsystematic** | [`nonsystematic`](./nonsystematic/README.md) | Exact | $O(1)$ expected | 1-bit redundancy | Non-systematic succinct sampling. |
| **Binary** | [`binary`](./binary/README.md) | Exact | $O(\log N)$ | $2N$ | Balanced binary tree search. |
| **Venkatraman** | [`venkatraman`](./venkatraman/README.md) | Exact | $O(N)$ worst | $2N$ | Sequential search on sorted cumulative probabilities. |
| **Additive** | [`additive`](./additive/README.md) | Approx | $O(1)$ | $O(1/\epsilon)$ | Epsilon-approximation; fastest overall in measured benchmarks. |
| **Naive** | [`naive`](./naive/README.md) | Exact | $O(N)$ | $0$ | Basic linear scan. |

## Usage

Every sampler takes a `urand.Source` to allow for high-performance or hardware-accelerated randomness.

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/urand/xorshift"
    "github.com/mortzdk/go-synopsis/pkg/sampling/solitaire/fivetable"
)

weights := []uint64{10, 20, 30, 40}
rng := xorshift.New(42)

// Create a sampler using Marsaglia's 5-table method
sampler := fivetable.New(weights, rng)

// Draw a sample
sample := sampler.Draw() // Returns 0, 1, 2, or 3
```

## Benchmarks (uniform distribution, N=100,000)

*Regenerated from `benchmark_report.html` (produced by `make report` from
`solitaire_benchmark_test.go`'s `BenchmarkLargeDistributions/Draw`, which
sweeps N=10,000/100,000/1,000,000 across uniform/skewed/zipf/sparse
weights). The table below fixes one configuration — `N=100,000`, uniform
weights — for an apples-to-apples comparison; absolute and relative
rankings shift somewhat across distributions and N (e.g. `FiveTable` and
`Quantized` scale differently than `Walkers`/`Vose` at `N=1,000,000`), so
consult `benchmark_report.html` or each package's own README for the full
sweep rather than treating this single slice as universal.*

| Implementation | Latency (ns/op) | Throughput (ops/sec) |
| :--- | :--- | :--- |
| **Additive** | ~5.9 ns | ~170M |
| **Quantized** | ~7.4 ns | ~135M |
| **Vose** | ~8.0 ns | ~125M |
| **Walkers** | ~8.1 ns | ~124M |
| **GuideTable** | ~16.2 ns | ~62M |
| **FiveTable** | ~22.1 ns | ~45M |
| **Systematic** | ~44.5 ns | ~22.5M |
| **Succinct** | ~60.4 ns | ~16.6M |
| **Nonsystematic** | ~91.2 ns | ~11.0M |
| **Binary** | ~126.5 ns | ~7.9M |
| **Naive** | ~40.7 µs | ~24.6K |
| **Venkatraman** | ~43.6 µs | ~22.9K |

## References

- Alastair J. Walker. *New fast method for generating discrete random numbers with arbitrary distributions*. 1974.
- George Marsaglia. *The 5-table method*.
- Karl Bringmann and Kasper Green Larsen. *Succinct Sampling from Discrete Distributions*. 2013.
- R. A. Kronmal and A. V. Peterson. *On the alias method for generating random variables from a discrete distribution*. 1979.
- Michael D. Vose. *A linear algorithm for generating random numbers with a given distribution*. IEEE Transactions on Software Engineering, 17(9):972-975, 1991.
- H. C. Chen and Y. Asau. *On generating random variates from an empirical distribution*. IIE Transactions, 6(2):163-166, 1974.
