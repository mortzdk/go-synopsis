# Synopsis

Synopsis is a high-performance Go library providing a collection of streaming algorithms, probabilistic data structures (sketches), succinct data structures, and sampling algorithms, built on a comprehensive suite of universal hash functions and random number generators.

Every algorithm in this library is grounded in academic research and optimized for execution speed and memory efficiency.

## Features

### Universal Hashing ([pkg/uhash](pkg/uhash))
A wide array of universal hash functions providing different trade-offs between speed and statistical strength:
- **CLHASH**: State-of-the-art, hardware-accelerated (CLMUL) universal hashing.
- **Tabulation Hashing**: Cache-efficient, 3-independent hashing.
- **Zobrist Hashing**: Fast $k$-independent hashing using 16-bit chunks.
- **PM+ (Polynomial Multiplication Plus)**: Highly optimized for Mersenne prime $2^{61}-1$.
- **Poly1305 / PolyHash**: Cryptographic-strength universal hashing based on polynomial evaluation.
- **Multiply-Shift**: Fast and portable 2-independent hashing.
- **Carter-Wegman**: Classic prime-based 2-universal hashing.
- **Twisted Tabulation Hashing**: Simple tabulation with a low-cost twist for stronger Chernoff-style concentration bounds.

### Frequency Estimation / Sketches ([pkg/frequency](pkg/frequency))
- **Count-Min Sketch** (`countmin.New`): Space-efficient frequency estimation of items in a stream, providing $L_1$-norm guarantees.
- **Count-Min Sketch with Conservative Update** (`countmincu.New`): Same dimensions and $L_1$-norm guarantee as Count-Min, with an update rule that never increases overestimation error at no extra cost; Cash-Register model only.
- **Count-Sketch** (`countsketch.New`): Unbiased variant providing $L_2$-norm guarantees, supporting turnstile (insert/delete) streams.
- **Count-Median Sketch** (`countmedian.New`): $L_1$ frequency estimation with reduced-bias, median-based queries.
- **Spectral Bloom Filter (SBF)** (`sbf.New`): Compact set-membership and frequency estimation filter.
- **WavingSketch** (`wavingsketch.New`): Unbiased frequency estimation using bucket-level swapping, tuned for skewed (Zipfian) streams.

### Heavy Hitters ([pkg/heavyhitter](pkg/heavyhitter))
Flat and hierarchical top-`k` trackers spanning both the Cash-Register (insert-only) and Turnstile (insert/delete) stream models:
- **Misra-Gries** / **Space Saving** / **Lossy Counting**: Deterministic, exact-key flat trackers for cash-register streams.
- **Sketch-TopK**: Approximate heap-based flat tracker backed by Count-Min or Count-Median sketches.
- **HeavyKeeper**: Approximate top-`k` tracker using fingerprint/counter buckets with probabilistic exponential-decay eviction, biasing retention toward large flows.
- **Randomized Group Testing** / **Sparse Recovery**: Randomized and peeling-based (IBLT) trackers for turnstile streams, including deletions.
- **Hierarchical Heavy Hitters (HHH)** and **Constant-Space HHH**: Approximate range/prefix trackers (e.g. IP subnets) over turnstile streams, with generalized branching factor $k \ge 2$.

### Cardinality Estimation ([pkg/cardinality](pkg/cardinality))
Distinct-count (cardinality) estimators trading memory for accuracy:
- **HyperLogLog** / **LogLog**: Dense-register estimators for very large cardinalities.
- **HyperLogLog++**: Practical successor to HyperLogLog, adding empirical bias correction and a sparse representation for lower memory use at low cardinality.
- **Adaptive Counting**: Switches internal estimators based on observed cardinality.
- **Flajolet-Martin (FM / PCSA)**: Classic probabilistic counting with stochastic averaging.
- **HyperBitBit**: Minimal two-register estimator for small memory budgets.
- **Linear Counting** / **MinCount**: Bitmap- and order-statistics-based estimators for small-to-medium cardinalities.

### Bitmaps ([pkg/bitmap](pkg/bitmap)) and Bitvectors ([pkg/bitvector](pkg/bitvector))
- **Bitmap backends**: Dense, Sparse (segmented), WAH (Word-Aligned Hybrid, operating directly in the compressed domain), EWAH (Enhanced Word-Aligned Hybrid, full 32-bit dirty words and wider run-length counters), and a Roaring Bitmap wrapper, each implementing a common `Bitmap`/`RankSelectBitmap` interface.
- **Bitvector backends**: Bytevector, Wordvector, and Simdvector for allocation-free bit-level storage and queries.
- **Rank structures** ([pkg/bitvector/rank](pkg/bitvector/rank)): Rank9, Interleaved, Poppy, Classic (Jacobson), Elias-Fano, and RRR (entropy-compressed).
- **Select structures** ([pkg/bitvector/bselect](pkg/bitvector/bselect)): Clark, Select9 (BMI2-accelerated), Sparse (Elias-Fano), RRR, and Binary Search.

### Sampling ([pkg/sampling](pkg/sampling))
- **Discrete distribution samplers** ([solitaire](pkg/sampling/solitaire)): Walker's Alias, Vose's Alias, Quantized Alias, FiveTable, Guide Table, Systematic, Succinct, Binary Search, Nonsystematic, Venkatraman, and Naive — drawing repeated indices from a fixed, weighted distribution.
- **Independent subset samplers** ([subset](pkg/sampling/subset)): Linear, SSS, USS, and Poisson — selecting each element independently with its own inclusion probability.
- **Reservoir samplers** ([reservoir](pkg/sampling/reservoir)): fixed-size $k$-samples from a stream or offline collection, both unweighted (Algorithm R, Algorithm L) and weighted (A-Res, A-ChaO, Chao, Efraimidis-Spirakis, Exact/ExactWalkers, Systematic, VarOpt, Vitter's Algorithm Z).

### Random Number Generators ([pkg/urand](pkg/urand))
Pluggable entropy sources behind a single `urand.Source` interface, so every algorithm above can be driven by the generator best suited to it:
- **MWC** / **Xorshift**: Fast, high-throughput bitwise generators for hot sampling/hashing paths.
- **GoRand**: Wraps the Go standard library for deterministic, reproducible seeding in tests.
- **RDRAND**: Hardware entropy source, suited for seeding rather than hot loops.

### Selection & Median Finding ([pkg/median](pkg/median))
In-place $k$-th order statistic / median algorithms: Floyd-Rivest, Hoare-partition Median, QuickSelect (median-of-three), Wirth, RandomizedQuickSelect, Median-of-Medians (BFPRT, worst-case linear-time), and pattern-defeating quicksort (pdqsort).

### Utility Data Structures
- **Collections** ([pkg/collection](pkg/collection)): Generic, allocation-free FIFO/LIFO queues (ring-buffer and slice-backed) and doubly-linked FIFO/LIFO lists.
- **PMU** ([pkg/pmu](pkg/pmu)): Hardware performance-counter instrumentation (instructions, cycles, cache misses, branch misses per op) for benchmarks, with Linux (`perf_event_open`), Windows (`QueryProcessCycleTime`), and macOS fallbacks.

## Installation

```bash
go get github.com/mortzdk/go-synopsis
```

## Performance

The core algorithms have been optimized for high-throughput streaming environments:
- **Allocation-Free Hot Paths**: `Update`, `Point`, `Hash`, `Sign`, and `Draw` operations avoid heap allocations.
- **Pre-serialized Hashing**: Sketches use pre-serialized hash parameters to minimize overhead in tight loops.
- **Power-of-Two Fast Paths**: Hash functions and sketches cache a power-of-two check to replace modulo division with bitwise masking wherever the configured width allows it, always falling back to exact modulo arithmetic for arbitrary widths.
- **Hardware Acceleration**: CLHASH leverages Intel/AMD `PCLMULQDQ` instructions with pure Go fallbacks; benchmarks can be instrumented with real hardware performance counters via `pkg/pmu`.

## Research & Documentation

This project maintains a strong connection to its theoretical foundations, grounded in academic work by its author, Morten Houmøller Nygaard, at Aarhus University:
- **["Estimating Frequencies and Finding Heavy Hitters"](https://cs.au.dk/~gerth/advising/thesis/jonas-nicolai-hovmand_morten-houmoeller-nygaard.pdf)** (Master's Thesis, Computer Science, Aarhus University, June 2016, with Jonas Nicolai Hovmand; supervised by Gerth Stølting Brodal and Kasper Green Larsen) provides the analytical foundation and experimental evaluation behind much of `pkg/frequency` and `pkg/heavyhitter`.
- **["Reservoir Sampling in a Non-Streaming Environment"](https://www.cs.au.dk/~gerth/madalgo/posters/16/pdf/kasper.pdf)** (MADALGO research poster, Aarhus University, 2016, with Kasper Green Larsen and Kasper Eenberg) investigates weighted, offline reservoir sampling and underlies the tree-based sampler in `pkg/sampling/reservoir/rstree`.

Beyond this:
- Original research papers are available in the `papers/` directory.
- See `papers/REFERENCES.md` for a full bibliography and implementation mapping.
- See `AGENTS.md` for project architecture and engineering standards (a general starting point for any AI coding agent working in this repo).
- See [docs/SELECTION_GUIDE.md](docs/SELECTION_GUIDE.md) for a comprehensive algorithm selection guide with benchmark figures and trade-offs across every package above.

## Usage Example

### Count-Min Sketch with Tabulation Hashing

```go
package main

import (
	"fmt"

	"github.com/mortzdk/go-synopsis/pkg/frequency/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
	"github.com/mortzdk/go-synopsis/pkg/urand/mwc"
)

func main() {
	s := countmin.New()
	h := tabulation.New(mwc.New(42)) // seeded random source backing the hash

	// Initialize with base, error probability (epsilon), and confidence (delta)
	s.Init(h, 2.0, 0.01, 0.001)

	// Update frequency
	s.Update(42, 100)

	// Query frequency
	fmt.Printf("Estimated frequency of 42: %d\n", s.Point(42))
}
```

## Benchmarking and Visualization

Synopsis includes a visual dashboard for performance analysis, covering every package above (including per-distribution views for heavy hitter benchmarks and optional PMU hardware-counter metrics). A snapshot from the last `make report` run is published at **[mortzdk.github.io/go-synopsis](https://mortzdk.github.io/go-synopsis/)** — it reflects whatever was last committed, not live, per-commit numbers.

To execute the benchmark suite and generate the interactive report yourself, run:

```bash
make report
```

The report will be generated at `./benchmark_report.html`.

## Development

Every change must pass `go vet ./...`, `staticcheck ./...`, and `go test ./...` (see `AGENTS.md`). To run these automatically:

```bash
make install-hooks
```

This points git at the repo-tracked hooks in `.githooks/`: a pre-commit hook (vet + staticcheck) and a pre-push hook (the full test suite). It's local enforcement only — convenient for catching problems before they leave your machine, not a server-side gate.

## License

This project is distributed under the MIT license. See [LICENSE](LICENSE) for the full text.
