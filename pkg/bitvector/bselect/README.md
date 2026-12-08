# bselect

`bselect` provides high-performance data structures to answer select queries on a bitvector. A select query `Select(j)` returns the 0-indexed position of the `j`-th set bit (1) in the bitvector.

Every implementation below builds its index once, at construction time, from the backing `bitvector.Bitvector` passed to `New()`, and never re-derives it afterward. Mutating that bitvector after the index is built silently desyncs the two, since no implementation holds a version/generation counter to detect the change - see the `Select` interface's doc comment in [`../bitvector.go`](../bitvector.go) for the full hazard. Build the index only once the bitvector has reached its final content.

## Implementations

| Implementation | Package | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- |
| **[Clark](clark/README.md)** | `clark` | $O(1)$ | $O(N)$ | Adaptive multi-level directory structure. See the benchmark table below for current relative standing - `RRR` and `Sparse` now measure faster at the density tested, while `Select9` trades per-call latency here for density-independent worst-case guarantees at sparser densities. |
| **[Select9](select9/README.md)** | `select9` | $O(1)$ | $O(N)$ | Primary inventory (every 512th one) plus a simplified two-tier secondary inventory (explicit positions for sparse blocks) bounds the worst case independent of density; uses BMI2 acceleration for the in-word scan. |
| **[Sparse](sparse/README.md)** | `sparse` | $O(1)$ | Minimal | **Space-efficient.** Based on Elias-Fano encoding for sparse bits. |
| **[RRR](rrr/README.md)** | `rrr` | $O(1)$ | $H_0$ | **Entropy-compressed.** Uses (class, offset) block encoding. |
| **[BinarySearch](binarysearch/README.md)**| `binarysearch` | $O(\log N)$ | 0* | Rank-based search (uses an external `Rank` index). |
| **[Broadword](broadword/README.md)** | `broadword` | $O(N)$ | 0 | Fast sequential scan using BMI2 `PDEP` hardware intrinsics. |
| **[Naive Popcount](naivepopcount/README.md)**| `naivepopcount` | $O(N)$ | 0 | Sequential scan using `Bitvector.OnesInRange`. |

*\*Space for BinarySearch depends on the provided Rank structure.*

**Experimental comparison**: `select9` also exports [`Select9Six`](select9/select9six.md) (`select9six.go`), a faithful six-tier reproduction of the paper's actual secondary-inventory construction (vs. `Select9`'s own simplified two-tier adaptation above). It is not wired into the `bselect` factory or `Select9`'s own type -- it exists purely for side-by-side benchmarking (`BenchmarkSelect9TierComparisonDensitySweep` in `select_benchmark_test.go`). Measured at a 10% one-density on a 20M-bit universe, `Select9Six` uses ~24x less secondary-index space than `Select9` (0.27x vs. 6.64x the raw bitmap's own bytes) at a ~2.2x higher per-`Select` time cost (461ns vs. 210ns); the two converge in both space and time as density drops, since both then fall back to the same explicit-position encoding. See `papers/REFERENCES.md`'s Vigna entry and `tasks/todo.md` for the full numbers and recommendation.

## Parameters

Every implementation listed above shares the same constructor shape: a single parameter.

- **bv** (`bitvector.Bitvector`): The bitvector to index for select queries. It is read once, in full, at construction time to build the implementation's internal index (inventory, directory, or encoded block structure); there is no separate size, density, or sampling-rate knob to tune. Because the index is built once and not re-derived, `bv` must already hold its final bit pattern before being passed to `New()` - see the hazard note above.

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
| **RRR** | **263.4 ns** | **~3.80M** |
| **Clark** | 288.4 ns | ~3.47M |
| **Sparse** | 315.9 ns | ~3.17M |
| **Select9** | 644.4 ns | ~1.55M |
| **BinarySearch** | 644.5 ns | ~1.55M |

(`BenchmarkSelectImplementations` in `select_benchmark_test.go`; Select9 and
BinarySearch are close enough here to be a near-tie. These numbers postdate
Select9's secondary-index addition - its `Space` in this same benchmark run
is 2,096 bytes at this density, versus Clark's 5,872 bytes: at 10% ones over
1M bits, primary blocks stay dense enough that few of them are sparse enough
to trigger the secondary inventory at all, so Select9 isn't actually paying
a space premium over Clark here. The space/time tradeoff the secondary
index does pay for becomes visible only at much sparser densities (see
`BenchmarkSelect9DensitySweep` in `select_benchmark_test.go`); see the
"Experimental comparison" note above for the full space/time tradeoff this
implies against `Select9Six`.)

## References

- David Richard Clark. *Compact Pat Trees*. PhD thesis, 1996.
- Raman, Raman, and Rao. *Succinct Indexable Dictionaries with Optimum Space*. 2002.
- Sebastiano Vigna. *Broadword Implementation of Rank/Select Queries*.
- Rodrigo González et al. *Practical Implementation of Rank and Select Queries*.
