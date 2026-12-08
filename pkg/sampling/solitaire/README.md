# Solitaire Sampling

`solitaire` provides high-performance algorithms for sampling from a discrete distribution. Given a set of weights $w_1, w_2, \dots, w_n$, these algorithms allow drawing an index $i$ with probability $p_i = \frac{w_i}{\sum w_j}$.

## Implementations

All algorithms are implemented in their own subpackages and follow a standard `New(weights, ...urand.Source)` constructor pattern.

| Implementation | Package | Type | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **FiveTable** | `fivetable` | Exact | $O(1)$ | $O(N)$ | **Fastest exact.** Marsaglia's 5-table method (30-bit precision). |
| **Walkers** | `walkers` | Exact | $O(1)$ | $2N$ | Classic Alias Method. Extremely fast. |
| **Vose** | `vose` | Exact | $O(1)$ | $2N$ | Vose's Alias Method. Highly stable $O(N)$ linear construction. |
| **Quantized** | `quantized` | Exact | $O(1)$ | $2N$ (uint32 tables) | Vose's Alias Method with fixed-point quantized weights; floating-point-free `Draw()`. |
| **GuideTable** | `guidetable` | Exact | $O(1)$ avg | $2N$ | Guide Table Method (Chen & Asau). Fast average search. |
| **Systematic** | `systematic` | Exact | $O(1)$ expected | $O(N)$ | Systematic sampling (Bringmann & Larsen). |
| **Succinct** | `succinct` | Exact | $O(1)$ expected | Succinct | Space-efficient systematic sampling. |
| **Nonsystematic** | `nonsystematic` | Exact | $O(1)$ expected | 1-bit redundancy | Non-systematic succinct sampling. |
| **Binary** | `binary` | Exact | $O(\log N)$ | $2N$ | Balanced binary tree search. |
| **Venkatraman** | `venkatraman` | Exact | $O(N)$ worst | $2N$ | Sequential search on sorted cumulative probabilities. |
| **Additive** | `additive` | Approx | $O(1)$ | $O(1/\epsilon)$ | Epsilon-approximation (fastest overall). |
| **Naive** | `naive` | Exact | $O(N)$ | $0$ | Basic linear scan. |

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

## Benchmarks (Zipf distribution)

*Note: this table predates `solitaire_benchmark_test.go`'s current `BenchmarkLargeDistributions` suite (which sweeps N=10,000/100,000/1,000,000 across uniform/skewed/zipf/sparse, not a single N=1000 case), and had duplicated, self-contradictory rows for Walkers/Vose that could not be reconciled from past benchmark records alone; a full regeneration via `make report` is recommended rather than trusting the remaining rows below at face value. Systematic/Succinct/Nonsystematic have been updated to the verified, controlled (`-cpu=1`, same-process A/B) `Draw()`-only numbers recorded for the fixed-point rejection-sampling conversion (see each package's own `BenchmarkDraw`); they are not from the same N/distribution as the other rows and are not directly comparable to them.*

| Implementation | Latency (ns/op) | Throughput (ops/sec) |
| :--- | :--- | :--- |
| **Walkers** | ~5.9 ns | ~169M |
| **Vose** | ~5.5 ns | ~181M |
| **GuideTable** | ~21.3 ns | ~47M |
| **Systematic** | ~37.4 ns | ~27M |
| **Succinct** | ~81.3 ns | ~12M |
| **Binary** | ~72.1 ns | ~14M |
| **Nonsystematic** | ~77.7 ns | ~13M |
| **Venkatraman** | ~252.9 ns | ~4M |
| **Naive** | ~539.1 ns | ~1.8M |

## References

- Alastair J. Walker. *New fast method for generating discrete random numbers with arbitrary distributions*. 1974.
- George Marsaglia. *The 5-table method*.
- Karl Bringmann and Kasper Green Larsen. *Succinct Sampling from Discrete Distributions*. 2013.
- R. A. Kronmal and A. V. Peterson. *On the alias method for generating random variables from a discrete distribution*. 1979.
- Michael D. Vose. *A linear algorithm for generating random numbers with a given distribution*. IEEE Transactions on Software Engineering, 17(9):972-975, 1991.
- H. C. Chen and Y. Asau. *On generating random variates from an empirical distribution*. IIE Transactions, 6(2):163-166, 1974.
