# bselect

`bselect` provides high-performance data structures to answer select queries on a bitvector. A select query `Select(j)` returns the 0-indexed position of the `j`-th set bit (1) in the bitvector.

## Implementations

| Implementation | Package | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Clark** | `clark` | $O(1)$ | $O(N)$ | **Fastest.** Adaptive multi-level directory structure. |
| **Select9** | `select9` | $O(1)$ | $O(N)$ | Primary inventory (every 512th one) plus a simplified two-tier secondary inventory (explicit positions for sparse blocks) bounds the worst case independent of density; uses BMI2 acceleration for the in-word scan. |
| **Sparse** | `sparse` | $O(1)$ | Minimal | **Space-efficient.** Based on Elias-Fano encoding for sparse bits. |
| **RRR** | `rrr` | $O(1)$ | $H_0$ | **Entropy-compressed.** Uses (class, offset) block encoding. |
| **BinarySearch**| `binarysearch` | $O(\log N)$ | 0* | Rank-based search (uses an external `Rank` index). |
| **Broadword** | `broadword` | $O(N)$ | 0 | Fast sequential scan using BMI2 `PDEP` hardware intrinsics. |
| **Naive Popcount**| `naivepopcount` | $O(N)$ | 0 | Sequential scan using `Bitvector.OnesInRange`. |

*\*Space for BinarySearch depends on the provided Rank structure.*

## Usage

```go
import (
    "github.com/mortzdk/go-synopsis/pkg/bitvector/wordvector"
    "github.com/mortzdk/go-synopsis/pkg/bitvector/bselect/clark"
)

// Create and populate a bitvector
bv := wordvector.New(1024)
bv.SetUint8(100, 1, 1)

// Wrap with Clark's constant-time index
s := clark.New(bv)

// Find position of the 1st set bit
pos, _ := s.Select(1) // Returns 100
```

## Benchmarks (1M bits)

| Implementation | Latency (ns/op) | Throughput (ops/sec) |
| :--- | :--- | :--- |
| **Clark** | **66.4 ns** | **~15.0M** |
| **Select9** | 116.1 ns | ~8.6M |
| **Sparse** | 125.8 ns | ~7.9M |
| **RRR** | 275.8 ns | ~3.6M |
| **BinarySearch** | 434.7 ns | ~2.3M |

## References

- David Richard Clark. *Compact Pat Trees*. PhD thesis, 1996.
- Raman, Raman, and Rao. *Succinct Indexable Dictionaries with Optimum Space*. 2002.
- Sebastiano Vigna. *Broadword Implementation of Rank/Select Queries*.
- Rodrigo González et al. *Practical Implementation of Rank and Select Queries*.
