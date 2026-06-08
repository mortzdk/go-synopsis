# Synopsis

Synopsis is a high-performance Go library providing a collection of streaming algorithms, probabilistic data structures (sketches), and a comprehensive suite of universal hash functions.

Every algorithm in this library is grounded in academic research and optimized for execution speed and memory efficiency.

## Features

### Universal Hashing (Advanced)
A wide array of universal hash functions providing different trade-offs between speed and statistical strength:
- **CLHASH**: State-of-the-art, hardware-accelerated (CLMUL) universal hashing (~25ns/op).
- **Tabulation Hashing**: Cache-efficient, 3-independent hashing (~23ns/op).
- **Zobrist Hashing**: Fast 3-independent hashing using 16-bit chunks (~30ns/op).
- **PM+ (Polynomial Multiplication Plus)**: Highly optimized for Mersenne prime $2^{61}-1$ (~27ns/op).
- **Poly1305 / PolyHash**: Cryptographic-strength universal hashing based on polynomial evaluation.
- **Multiply-Shift**: Fast and portable 2-independent hashing.
- **Carter-Wegman**: Classic prime-based 2-universal hashing.

### Sketches & Filters (Frequency Estimation)
- **Count-Min Sketch** (`countmin.New`): Space-efficient frequency estimation of items in a stream, providing $L_1$-norm guarantees.
- **Count-Sketch** (`countsketch.New`): Variation for skewed distributions, providing $L_2$-norm guarantees.
- **Count-Median Sketch** (`countmedian.New`): Provides $L_1$ frequency estimation with unbiased median-based queries.
- **Spectral Bloom Filter (SBF)** (`sbf.New`): Compact set-membership and frequency estimation filter using multiple hashing functions.
- **WavingSketch** (`wavingsketch.New`): State-of-the-art unbiased frequency estimation using bucket-level swapping.

### Heavy Hitters
- **Hierarchical Heavy Hitters**: Efficiently find the most frequent items and their ranges in a data stream using prefix hierarchies.

### Utility Data Structures
- **BitVector/ByteVector**: Memory-efficient bit and byte manipulation.
- **Collections**: Basic FIFO/LIFO queues and Linked Lists.

## Installation

```bash
go get github.com/mortzdk/go-synopsis
```

## Performance

The core algorithms have been optimized for high-throughput streaming environments:
- **Allocation-Free Hot Paths**: `Update`, `Point`, `Hash`, and `Sign` operations avoid heap allocations.
- **Pre-serialized Hashing**: Sketches use pre-serialized hash parameters to minimize overhead in tight loops.
- **Hardware Acceleration**: CLHASH leverages Intel/AMD `PCLMULQDQ` instructions with pure Go fallbacks.

## Research & Documentation

This project maintains a strong connection to its theoretical foundations. 
- Original research papers are available in the `papers/` directory.
- See `papers/REFERENCES.md` for a full bibliography and implementation mapping.
- See `GEMINI.md` for project architecture and engineering standards.
- See [docs/SELECTION_GUIDE.md](file:///home/mortz/Workspace/Synopsis/docs/SELECTION_GUIDE.md) for a comprehensive algorithm selection guide and trade-offs.

## Usage Example

### Count-Min Sketch with Tabulation Hashing

```go
package main

import (
	"fmt"
	"github.com/mortzdk/go-synopsis/pkg/sketch/countmin"
	"github.com/mortzdk/go-synopsis/pkg/uhash/tabulation"
)

func main() {
	s := countmin.New()
	h := tabulation.New()
	
	// Initialize with base, error probability (epsilon), and confidence (delta)
	s.Init(h, 2.0, 0.01, 0.001)

	// Update frequency
	s.Update(42, 100)

	// Query frequency
	fmt.Printf("Estimated frequency of 42: %d\n", s.Point(42))
}
```

## Benchmarking and Visualization

Synopsis includes a premium visual dashboard for performance analysis. To execute the benchmark suite and generate the interactive report, run:

```bash
make report
```

The report will be generated at `./benchmark_report.html`.

## License

This project is distributed under the MIT license. See headers in source files for more information.
