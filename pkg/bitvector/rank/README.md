# rank

`rank` provides high-performance data structures to answer rank queries on a bitvector. A rank query `Rank(i)` returns the number of set bits (1s) in the range `[0, i)` of the bitvector.

Every implementation below builds its directory once, at construction time, from the backing `bitvector.Bitvector` passed to `New()`. None of them re-derive that directory on each `Rank()` call, and none detect a mutation after the fact - if the backing bitvector is written to after the index is built (directly, or via a `SetRange`/`SetUint*` call whose possibly-reallocated return value is assigned elsewhere), `Rank()` silently returns results computed against the old bits instead of erroring. See the `Rank` interface's doc comment in [`bitvector.go`](../bitvector.go) for the full hazard. Build the index only once the bitvector has reached its final content.

## Implementations

| Implementation | Package | Time | Space | Notes |
| :--- | :--- | :--- | :--- | :--- |
| [**Rank9**](rank9/README.md) | `rank9` | $O(1)$ | ~25% | **Fastest overall.** Vigna's interleaved directory. |
| [**Interleaved**](interleaved/README.md) | `interleaved` | $O(1)$ | ~12.5% | Interleaved absolute/relative directory. |
| [**Poppy**](poppy/README.md) | `poppy` | $O(1)$ | ~3.2% | **Most space-efficient $O(1)$.** Zhou et al.'s real 3-level interleaved L0/L1/L2 directory (one 32-bit cumulative L1 count plus three packed 10-bit raw L2 counts per 2048-bit lower block, reusing Vigna's rank9 interleaving technique) - measured 3.19% overhead at n=1,000,000 bits, matching the paper's claimed ~3.1-3.2%. |
| [**Popcount**](popcount/README.md) | `popcount` | $O(1)$ | $O(N)$ | Two-level directory using hardware popcount. |
| [**Classic**](classic/README.md) | `classic` | $O(1)$ | $O(N)$ | Two-level directory using Jacobson lookup table. |
| [**EF**](ef/README.md) | `ef` | $O(1)$* | Minimal | Elias-Fano predecessor search for sparse bits. |
| [**RRR**](rrr/README.md) | `rrr` | $O(1)$ | $H_0$ | Entropy-compressed rank queries. |
| [**Naive Popcount**](naivepopcount/README.md) | `naivepopcount` | $O(N)$ | $0$ | Sequential scan using `Bitvector.OnesInRange`. |

*\*EF Rank time complexity is $O(1)$ average case with directory, $O(log(N/m))$ worst case.*

## Parameters

Every implementation listed above shares the same constructor shape: a single parameter.

- **bv** (`bitvector.Bitvector`): The bitvector to index for rank queries. It is read once, in full, at construction time to build the implementation's internal directory (two-level counts, interleaved blocks, or an entropy-compressed encoding); there is no separate block-size or sampling-rate knob exposed to the caller. Because the directory is built once and not re-derived, `bv` must already hold its final bit pattern before being passed to `New()` - see the hazard note above.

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
| **Rank9** | **~6.72M** | **148.7 ns** |
| **Interleaved** | ~6.38M | 156.8 ns |
| **Poppy** | ~6.29M | 159.1 ns |
| **Popcount** | ~5.42M | 184.4 ns |
| **Classic** | ~5.18M | 192.9 ns |
| **RRR** | ~3.52M | 283.8 ns |
| **EF** | ~2.90M | 344.9 ns |
| **Naive Popcount** | ~0.19M | 5,315 ns |

(`BenchmarkRank` in `pkg/bitvector/rank/rank_benchmark_test.go`, run in
isolation with no other benchmarks competing for CPU; each iteration calls
`b.StopTimer()`/`b.StartTimer()` around a fresh random query, so the
absolute ns/op above includes real timer and `rand.Intn` overhead on top of
each structure's actual `Rank()` cost - treat these as relative comparisons
between implementations on the same hardware/run, not as a measurement of
`Rank()` in isolation. These implementations cluster somewhat (Interleaved
through Classic all within ~25% of each other), with RRR and EF trailing
further behind; re-running this benchmark on a loaded machine can noticeably
reorder that middle group, though Rank9 has consistently led and Naive
Popcount has consistently trailed across repeated runs.)

## References

- Sebastiano Vigna. *Broadword Implementation of Rank/Select Queries*.
- Zhou et al. *Space-Efficient, High-Performance Rank and Select*. 2013.
- Rodrigo González, Szymon Grabowski, Veli Mäkinen, and Gonzalo Navarro. *Practical Implementation of Rank and Select Queries*.
- Guy Joseph Jacobson. *Succinct Static Data Structures*.
- Raman, Raman, and Rao. *Succinct Indexable Dictionaries with Optimum Space*. 2002.
