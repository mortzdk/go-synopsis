# sketch

`sketch` provides interfaces and common definitions for streaming sketches. In streaming algorithms, a sketch is a probabilistic data structure that processes a continuous stream of data in a single pass using highly constrained memory, offering strong guarantees on approximation error and failure probability.

## Theoretical Background

Sketches approximate frequency queries for an element $i$ in a stream of L1 norm $N$.

### Key Parameters and Guarantees
- **$\epsilon$ (Approximation Error)**: The error bound of a query estimate $\hat{a}_i$ relative to the true count $a_i$. The sketch guarantees that:
  $$\hat{a}_i \le a_i + \epsilon N$$
- **$\delta$ (Failure Probability)**: The confidence bounds. The approximation guarantee holds with probability at least $1 - \delta$:
  $$P\left(\hat{a}_i > a_i + \epsilon N\right) \le \delta$$
- **Logarithmic Base ($b$)**: Used in the physical layout optimization. The sketch dimensions (width $w$ and depth $d$) are configured as:
  $$w = \lceil \frac{b \cdot c}{\epsilon} \rceil, \quad d = \lceil \frac{\log_b(1/\delta)}{\log_2(b)} \rceil$$
  where $c$ is the universality constant of the chosen hash function.

---

## The Sketch Interface

All Synopsis sketches implement the common `Sketch` interface:

```go
type Sketch interface {
	// Init initializes the sketch according to error-guaranteeing parameters.
	Init(hash uhash.Uhash, base float64, epsilon float64, delta float64) error

	// InitFixed initializes the sketch with fixed width and depth.
	InitFixed(hash uhash.Uhash, base float64, width int64, depth int64) error

	// Update increments/decrements the count of index i by value c.
	Update(i int64, c int64)

	// Point returns the estimated frequency of index i.
	Point(i int64) int64

	// RangeSum estimates the sum of frequencies in the closed interval [l, r].
	RangeSum(l int64, r int64) int64

	// Reset clears all counters.
	Reset()

	// Depth returns the number of hash functions (rows) in the sketch.
	Depth() int64

	// Width returns the number of counters (columns) per row.
	Width() int64

	// Epsilon returns the approximation error parameter.
	Epsilon() float64

	// Delta returns the failure probability parameter.
	Delta() float64

	// Base returns the logarithmic base.
	Base() float64

	// Space returns the memory footprint in bytes.
	Space() uint64
}
```

---

## Implementations

- **[Count-Min Sketch](countmin/README.md)**: Standard probabilistic sketch that always overestimates element frequencies (no underestimation) due to collision accumulation, using minimum extraction across rows.
- **[Count-Median Sketch](countmedian/README.md)**: An unbiased variant of the Count-Min sketch that incorporates sign-based hashing and median estimation, allowing negative updates and eliminating systematic overestimation.

---

## Performance Optimization: Power-of-Two Widths

While the library's `Init` method uses theoretical widths calculated directly from $\epsilon$ and $\delta$, you can significantly increase throughput by manually selecting **power-of-two widths** (e.g., 256, 1024, 65536) via the `InitFixed` method.

### Why it works
When the sketch width is exactly $2^k$, many high-performance hash functions (such as `MultiplyShift` and `CLHASH`) can replace expensive integer modulo operations with simple bit-shifts and AND operations.

### How to optimize
If your application is CPU-bound, round your desired width up to the nearest power of two and initialize the sketch using `InitFixed`:

```go
width := int64(1024) // A power of two
depth := int64(32)
s.InitFixed(hash, base, width, depth)
```

In benchmarks, using power-of-two widths with bit-shift optimized hash functions can provide a **~1.5x to 2x speedup** in the hot `Update` and `Point` query loops.
