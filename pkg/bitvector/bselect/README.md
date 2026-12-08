# bselect

`bselect` provides high-performance data structures to answer select queries on a bitvector. A select query `Select(j)` returns the 0-indexed position of the `j`-th set bit (1) in the bitvector.

Every implementation below builds its index once, at construction time, from the backing `bitvector.Bitvector` passed to `New()`, and never re-derives it afterward. Mutating that bitvector after the index is built silently desyncs the two, since no implementation holds a version/generation counter to detect the change - see the `Select` interface's doc comment in [`../bitvector.go`](../bitvector.go) for the full hazard. Build the index only once the bitvector has reached its final content.

## Implementations

| Implementation | Package | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **Clark** | `clark` | $O(1)$ | $O(N)$ | Adaptive multi-level directory structure. See the benchmark table below for current relative standing - `Select9` and `RRR` now measure at least as fast at the density tested. |
| **Select9** | `select9` | $O(1)$ | $O(N)$ | Primary inventory (every 512th one) plus a simplified two-tier secondary inventory (explicit positions for sparse blocks) bounds the worst case independent of density; uses BMI2 acceleration for the in-word scan. |
| **Sparse** | `sparse` | $O(1)$ | Minimal | **Space-efficient.** Based on Elias-Fano encoding for sparse bits. |
| **RRR** | `rrr` | $O(1)$ | $H_0$ | **Entropy-compressed.** Uses (class, offset) block encoding. |
| **BinarySearch**| `binarysearch` | $O(\log N)$ | 0* | Rank-based search (uses an external `Rank` index). |
| **Broadword** | `broadword` | $O(N)$ | 0 | Fast sequential scan using BMI2 `PDEP` hardware intrinsics. |
| **Naive Popcount**| `naivepopcount` | $O(N)$ | 0 | Sequential scan using `Bitvector.OnesInRange`. |

*\*Space for BinarySearch depends on the provided Rank structure.*

**Experimental comparison**: `select9` also exports `Select9Six` (`select9six.go`), a faithful six-tier reproduction of the paper's actual secondary-inventory construction (vs. `Select9`'s own simplified two-tier adaptation above). It is not wired into the `bselect` factory or `Select9`'s own type -- it exists purely for side-by-side benchmarking (`BenchmarkSelect9TierComparisonDensitySweep` in `select_benchmark_test.go`). Measured at a 10% one-density on a 20M-bit universe, `Select9Six` uses ~24x less secondary-index space than `Select9` (0.27x vs. 6.64x the raw bitmap's own bytes) at a ~2.2x higher per-`Select` time cost (461ns vs. 210ns); the two converge in both space and time as density drops, since both then fall back to the same explicit-position encoding. See `papers/REFERENCES.md`'s Vigna entry and `tasks/todo.md` for the full numbers and recommendation.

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

## Benchmarks (1M bits, 10% one-density)

| Implementation | Latency (ns/op) | Throughput (ops/sec) |
| :--- | :--- | :--- |
| **Select9** | **343.2 ns** | **~2.91M** |
| **RRR** | 350.1 ns | ~2.86M |
| **Clark** | 451.9 ns | ~2.21M |
| **Sparse** | 687.5 ns | ~1.45M |
| **BinarySearch** | 2,024 ns | ~0.49M |

(`BenchmarkSelectImplementations` in `select_benchmark_test.go`; Select9 and
RRR are close enough here to be a near-tie. These numbers postdate Select9's
secondary-index addition - its `Space` in this same benchmark run is now
888,448 bytes at this density, versus Clark's 5,872 bytes, reflecting the
space Select9 trades for its flat, density-independent latency; see the
"Experimental comparison" note above for the full space/time tradeoff this
implies against `Select9Six`.)

## References

- David Richard Clark. *Compact Pat Trees*. PhD thesis, 1996.
- Raman, Raman, and Rao. *Succinct Indexable Dictionaries with Optimum Space*. 2002.
- Sebastiano Vigna. *Broadword Implementation of Rank/Select Queries*.
- Rodrigo González et al. *Practical Implementation of Rank and Select Queries*.
