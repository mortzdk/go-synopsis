# rank

`rank` provides high-performance data structures to answer rank queries on a bitvector. A rank query `Rank(i)` returns the number of set bits (1s) in the range `[0, i)` of the bitvector.

## Implementations

| Implementation | Package | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Rank9** | `rank9` | $O(1)$ | ~25% | **Fastest overall.** Vigna's interleaved directory. |
| **Interleaved** | `interleaved` | $O(1)$ | ~12.5% | Interleaved absolute/relative directory. |
| **Poppy** | `poppy` | $O(1)$ | < 4% | **Most space-efficient $O(1)$.** Zhou et al. multi-level. |
| **Popcount** | `popcount` | $O(1)$ | $O(N)$ | Two-level directory using hardware popcount. |
| **Classic** | `classic` | $O(1)$ | $O(N)$ | Two-level directory using Jacobson lookup table. |
| **EF** | `ef` | $O(1)$* | Minimal | Elias-Fano predecessor search for sparse bits. |
| **RRR** | `rrr` | $O(1)$ | $H_0$ | Entropy-compressed rank queries. |
| **Naive Popcount** | `naivepopcount` | $O(N)$ | $0$ | Sequential scan using `Bitvector.OnesInRange`. |

*\*EF Rank time complexity is $O(1)$ average case with directory, $O(log(N/m))$ worst case.*

## Usage

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
    "github.com/mortzdk/go-synopsis/pkg/bitvector/rank/rank9"
)

// Create and populate a bitvector
bv := wordvector.New(1024)
bv.SetUint64(0, 64, 0xFFFFFFFFFFFFFFFF)

// Wrap with Rank9 index
r := rank9.New(bv)

// Query rank at index 100
count := r.Rank(100) // Returns number of 1s in bits 0..99
```

## Benchmarks (1M bits)

| Implementation | Throughput (ops/sec) | Latency (ns/op) |
| :--- | :--- | :--- |
| **Rank9** | **~30.8M** | **32.5 ns** |
| **Interleaved** | ~25.3M | 39.5 ns |
| **Poppy** | ~17.8M | 56.1 ns |
| **Classic** | ~20.5M | 48.9 ns |
| **Popcount** | ~20.2M | 49.6 ns |
| **RRR** | ~7.1M | 140.6 ns |
| **EF** | ~6.5M | 152.8 ns |
| **Naive Popcount** | ~0.12M | 8494 ns |

## References

- Sebastiano Vigna. *Broadword Implementation of Rank/Select Queries*.
- Zhou et al. *Space-Efficient, High-Performance Rank and Select*. 2013.
- Rodrigo González, Szymon Grabowski, Veli Mäkinen, and Gonzalo Navarro. *Practical Implementation of Rank and Select Queries*.
- Guy Joseph Jacobson. *Succinct Static Data Structures*.
- Raman, Raman, and Rao. *Succinct Indexable Dictionaries with Optimum Space*. 2002.
