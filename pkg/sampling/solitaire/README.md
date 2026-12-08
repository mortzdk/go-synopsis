# Solitaire Sampling

`solitaire` provides high-performance algorithms for sampling from a discrete distribution. Given a set of weights $w_1, w_2, \dots, w_n$, these algorithms allow drawing an index $i$ with probability $p_i = \frac{w_i}{\sum w_j}$.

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
